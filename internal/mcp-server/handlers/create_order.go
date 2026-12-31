package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/dataLayer/users"

	"github.com/mark3labs/mcp-go/mcp"
)

type CreateOrderResult struct {
	UserFound  bool          `json:"userFound"`
	Authorised bool          `json:"authorised"`
	Reason     string        `json:"reason,omitempty"` // why no order was created
	Order      *OrderDetails `json:"order,omitempty"`
}

// CreateOrder places an order for the customer that the user belongs to. The
// caller can't choose the customer, date or price.
func CreateOrder(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	var args struct {
		Items []struct {
			ProductID string `json:"productId"`
			Quantity  int    `json:"quantity"`
		} `json:"items"`
	}
	if err := request.BindArguments(&args); err != nil {
		return mcp.NewToolResultError("items must be a list of productId and whole-number quantity"), nil
	}

	user, found := users.Find(username)
	if !found {
		return mcp.NewToolResultJSON(CreateOrderResult{Reason: reasonUserNotFound})
	}
	if !canOrder(user) {
		return mcp.NewToolResultJSON(CreateOrderResult{UserFound: true, Reason: reasonNotCustomer})
	}

	items := make([]orders.Item, 0, len(args.Items))
	for _, item := range args.Items {
		items = append(items, orders.Item{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	order, err := orders.Create(user.CustomerID, items)
	if err != nil {
		return mcp.NewToolResultJSON(CreateOrderResult{UserFound: true, Authorised: true, Reason: err.Error()})
	}
	details, err := orderDetails(order)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultJSON(CreateOrderResult{UserFound: true, Authorised: true, Order: details})
}
