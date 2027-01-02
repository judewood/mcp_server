package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func checkRefund() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("check_refund",
			mcp.WithDescription("Decide on a customer's request for a refund, by cancelling an order they have paid for or returning products. To cancel an order that has been neither paid for nor dispatched, use cancel_order instead. If the order can be cancelled, this cancels it, which can't be undone, so call it only when the customer has asked for a refund and not just whether they could have one. Show the customer the message it returns. Decisions: CANCELLED, the order has been cancelled; RETURN_APPROVED, the products can be sent back; REFUSED; CONTACT_SUPPORT, a person must decide. The user must hold the Customer claim and belong to the customer who placed the order, which this tool looks up"),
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
			mcp.WithArray("items",
				mcp.Required(),
				mcp.Description("The products the customer wants refunded. To cancel an order, list everything in it"),
				mcp.MinItems(1),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"productId": map[string]any{"type": "string", "description": "The product's GUID, as returned by get_customer"},
						"quantity":  map[string]any{"type": "integer", "minimum": 1},
						"condition": map[string]any{
							"type":        "string",
							"enum":        handlers.Conditions,
							"description": "What the customer says about the product. NOT_FIT_FOR_PURPOSE: faulty or damaged on arrival. NOT_RECEIVED: it hasn't arrived, or hasn't been dispatched",
						},
					},
					"required": []string{"productId", "quantity", "condition"},
				}),
			),
			mcp.WithString("recommendation",
				mcp.Required(),
				mcp.Enum(handlers.Recommendations...),
				mcp.Description("Whether you think the policies allow the refund. ALLOW: they do. REFUSE: they don't. UNSURE: they don't cover it, or you have doubts about what the customer says"),
			),
			mcp.WithOutputSchema[handlers.CheckRefundResult](),
		),
		Handler: handlers.CheckRefund,
	}
}
