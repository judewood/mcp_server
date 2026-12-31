package tools

import (
	"mcp-server-one/internal/mcp-server/dataLayer/orders"
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func createOrder() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("create_order",
			mcp.WithDescription("Place a new order, which takes the products from stock. The order is for the customer the user belongs to, dated today and unpaid. The user must hold the Customer claim, which this tool looks up, so verify_user does not need to be called first. If no order is returned, none was placed and reason says why. Each call places another order, so don't repeat one that succeeded"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithArray("items",
				mcp.Required(),
				mcp.Description("The products to order"),
				mcp.MinItems(1),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"productId": map[string]any{"type": "string", "description": "The product's GUID, as returned by list_products"},
						"quantity":  map[string]any{"type": "integer", "minimum": 1, "maximum": orders.MaxQuantity},
					},
					"required": []string{"productId", "quantity"},
				}),
			),
			mcp.WithOutputSchema[handlers.CreateOrderResult](),
		),
		Handler: handlers.CreateOrder,
	}
}
