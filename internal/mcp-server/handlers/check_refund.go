package handlers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/products"

	"github.com/mark3labs/mcp-go/mcp"
)

// What the AI thinks should happen. It can only make the decision stricter: if it
// doesn't recommend a refund that the rules allow, a person decides.
const (
	RecommendAllow  = "ALLOW"
	RecommendRefuse = "REFUSE"
	RecommendUnsure = "UNSURE"
)

// The state of a product, according to the customer.
const (
	ConditionUnopened         = "UNOPENED"
	ConditionOpened           = "OPENED"
	ConditionNotFitForPurpose = "NOT_FIT_FOR_PURPOSE"
	ConditionNotReceived      = "NOT_RECEIVED"
)

const (
	DecisionCancelled      = "CANCELLED"       // the order has now been cancelled
	DecisionReturnApproved = "RETURN_APPROVED" // the products can be sent back
	DecisionRefused        = "REFUSED"
	DecisionContactSupport = "CONTACT_SUPPORT" // a person must decide
)

var (
	Recommendations = []string{RecommendAllow, RecommendRefuse, RecommendUnsure}
	Conditions      = []string{ConditionUnopened, ConditionOpened, ConditionNotFitForPurpose, ConditionNotReceived}
)

// returnDays must match policies/returns.md, as must the rules in decideReturn.
const returnDays = 14

const (
	messageCancelled      = "Your order has been cancelled."
	messageAlready        = "This order has already been cancelled."
	messageContactSupport = "It is not possible to refund this order at the moment. Please contact the customer support team."
	messageTooLate        = "This order can't be returned because it was dispatched more than 14 days ago."
	messageApproved       = "Your return has been approved. Please contact the customer support team to arrange it. "
	messageFreePostage    = "You don't need to pay the return postage."
	messagePayPostage     = "You will need to pay the return postage."
)

type CheckRefundResult struct {
	Authorised bool   `json:"authorised"`
	Reason     string `json:"reason,omitempty"`
	Decision   string `json:"decision,omitempty"`
	Message    string `json:"message,omitempty"` // to show to the customer
}

type refundItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
	Condition string `json:"condition"`
}

// CheckRefund decides on a customer's request for a refund, and cancels the order
// if it can be. It relies on the order itself for everything but the condition of
// the products, which only the customer knows.
func CheckRefund(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	orderID, err := request.RequireString("orderId")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	recommendation := request.GetString("recommendation", "")
	if !slices.Contains(Recommendations, recommendation) {
		return mcp.NewToolResultError("recommendation must be one of " + strings.Join(Recommendations, ", ")), nil
	}
	var args struct {
		Items []refundItem `json:"items"`
	}
	if err := request.BindArguments(&args); err != nil {
		return mcp.NewToolResultError("items must be a list of productId, whole-number quantity and condition"), nil
	}

	order, denied := ownOrder(username, orderID)
	if denied != "" {
		return mcp.NewToolResultJSON(CheckRefundResult{Reason: deny(ctx, request.Params.Name, denied)})
	}
	if order.PaymentDate == nil && order.DispatchDate == nil && order.CancelledDate == nil {
		return mcp.NewToolResultError("there is nothing to refund because the order has not been paid for. To cancel it, use cancel_order"), nil
	}
	if err := checkItems(order, args.Items); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	decision, message, err := decide(order, args.Items, recommendation, time.Now())
	if err != nil {
		return nil, err
	}
	if decision == DecisionCancelled {
		// The order may have changed since it was read, so Cancel checks it again.
		if err := orders.Cancel(order.ID); errors.Is(err, orders.ErrCannotCancel) {
			decision, message = DecisionContactSupport, messageContactSupport
		} else if err != nil {
			return nil, err
		}
	}
	logging.From(ctx).Info("refund checked", "orderId", order.ID, "recommendation", recommendation, "decision", decision, "message", message)
	return mcp.NewToolResultJSON(CheckRefundResult{Authorised: true, Decision: decision, Message: message})
}

// checkItems finds mistakes that the AI can correct.
func checkItems(order orders.Order, items []refundItem) error {
	if len(items) == 0 {
		return errors.New("items must list the products to refund")
	}
	left := map[string]int{}
	for _, item := range order.Items {
		left[item.ProductID] += item.Quantity
	}
	for _, item := range items {
		if !slices.Contains(Conditions, item.Condition) {
			return errors.New("condition must be one of " + strings.Join(Conditions, ", "))
		}
		if item.Quantity < 1 || item.Quantity > left[item.ProductID] {
			return fmt.Errorf("the order does not include %d of product %s", item.Quantity, item.ProductID)
		}
		left[item.ProductID] -= item.Quantity
	}
	return nil
}

// decide applies the policies. It changes nothing.
func decide(order orders.Order, items []refundItem, recommendation string, now time.Time) (decision, message string, err error) {
	switch {
	case order.CancelledDate != nil:
		return DecisionRefused, messageAlready, nil
	case order.PaymentDate == nil:
		return DecisionContactSupport, messageContactSupport, nil
	case order.DispatchDate != nil:
		decision, message, err = decideReturn(*order.DispatchDate, items, now)
	case wholeOrder(order, items):
		decision, message = DecisionCancelled, messageCancelled
	default: // the policies don't cover cancelling part of an order
		return DecisionContactSupport, messageContactSupport, nil
	}
	if err == nil && decision != DecisionRefused && recommendation != RecommendAllow {
		return DecisionContactSupport, messageContactSupport, nil
	}
	return decision, message, err
}

func decideReturn(dispatchDate string, items []refundItem, now time.Time) (decision, message string, err error) {
	dispatched, err := time.Parse(time.DateOnly, dispatchDate)
	if err != nil {
		return "", "", err
	}
	// Dates in the form YYYY-MM-DD compare in date order.
	if now.Format(time.DateOnly) > dispatched.AddDate(0, 0, returnDays).Format(time.DateOnly) {
		return DecisionRefused, messageTooLate, nil
	}
	var opened []string // that had to be unopened
	allUnfit := true
	for _, item := range items {
		if item.Condition == ConditionNotReceived { // not covered by the policies
			return DecisionContactSupport, messageContactSupport, nil
		}
		allUnfit = allUnfit && item.Condition == ConditionNotFitForPurpose
		if item.Condition != ConditionOpened {
			continue
		}
		p, ok := products.FindByID(item.ProductID)
		if !ok {
			return "", "", fmt.Errorf("unknown product %s", item.ProductID)
		}
		if p.ReturnUnopenedOnly && !slices.Contains(opened, p.Name) {
			opened = append(opened, p.Name)
		}
	}
	if len(opened) > 0 {
		return DecisionRefused, "We can't accept this return because these products can be returned only if they are unopened: " + strings.Join(opened, ", ") + ".", nil
	}
	if allUnfit {
		return DecisionReturnApproved, messageApproved + messageFreePostage, nil
	}
	return DecisionReturnApproved, messageApproved + messagePayPostage, nil
}

// wholeOrder reports whether items, which checkItems has passed, are everything in
// the order.
func wholeOrder(order orders.Order, items []refundItem) bool {
	left := 0
	for _, item := range order.Items {
		left += item.Quantity
	}
	for _, item := range items {
		left -= item.Quantity
	}
	return left == 0
}
