package handlers

import (
	"context"
	"errors"
	"strings"

	"mcp-server-one/internal/logging"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"

	"github.com/mark3labs/mcp-go/mcp"
)

type CancelOrderResult struct {
	Authorised bool          `json:"authorised"`
	Reason     string        `json:"reason,omitempty"` // why the order was not cancelled
	Order      *OrderDetails `json:"order,omitempty"`  // the cancelled order
}

// CancelOrder cancels an order that is neither paid nor dispatched, so there is
// nothing to refund. CheckRefund handles paid orders.
func CancelOrder(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	orderID, err := request.RequireString("orderId")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	why := strings.TrimSpace(request.GetString("reason", ""))
	if why == "" {
		return mcp.NewToolResultError("reason must say why the order is being cancelled"), nil
	}

	order, denied := ownOrder(username, orderID)
	if denied != "" {
		return mcp.NewToolResultJSON(CancelOrderResult{Reason: deny(ctx, request.Params.Name, denied)})
	}
	refuse := func(reason string) (*mcp.CallToolResult, error) {
		logging.From(ctx).Info("order not cancelled", "orderId", order.ID, "reason", why, "refusedBecause", reason)
		return mcp.NewToolResultJSON(CancelOrderResult{Authorised: true, Reason: reason})
	}
	switch {
	case order.CancelledDate != nil:
		return refuse("the order has already been cancelled")
	case order.DispatchDate != nil:
		return refuse("the order has been dispatched, so it can't be cancelled")
	case order.PaymentDate != nil:
		return refuse("the order has been paid for, so use check_refund instead")
	}
	// The order may have changed since it was read, so Cancel checks it again.
	if err := orders.Cancel(order.ID); errors.Is(err, orders.ErrCannotCancel) {
		return refuse(err.Error())
	} else if err != nil {
		return nil, err
	}
	logging.From(ctx).Info("order cancelled", "orderId", order.ID, "reason", why)

	order, _ = orders.FindByID(order.ID)
	details, err := orderDetails(order)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultJSON(CancelOrderResult{Authorised: true, Order: details})
}
