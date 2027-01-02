package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func cancelOrder() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("cancel_order",
			mcp.WithDescription("Cancel a whole order that has been neither paid for nor dispatched, and return its products to stock. For an order that has been paid for, use check_refund instead. This can't be undone, so call it only when the customer has asked to cancel and not just whether they could. If no order is returned, it was not cancelled and reason says why. The user must hold the Customer claim and belong to the customer who placed the order, which this tool looks up"),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithString("orderId",
				mcp.Required(),
				mcp.Description("The order's GUID, as returned by get_customer"),
			),
			mcp.WithString("reason",
				mcp.Required(),
				mcp.MinLength(1),
				mcp.Description("Why the order is being cancelled, in one short sentence, for the logs. Use the customer's reason if they gave one, otherwise say that they gave none. Don't include names or contact details"),
			),
			mcp.WithOutputSchema[handlers.CancelOrderResult](),
		),
		Handler: handlers.CancelOrder,
	}
}
