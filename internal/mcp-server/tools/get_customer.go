package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func getCustomer() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("get_customer",
			mcp.WithDescription("Get a customer's details and orders. Prices and totals are in pence, so 850 is £8.50. An order's dispatchDate is null if it hasn't been dispatched yet, and its paymentDate is null if the customer hasn't paid yet. Its cancelledDate is null unless it has been cancelled. With the CSM Supervisor claim any customer can be viewed; with CSM only customers the user is an account manager for; with Customer only the one the user belongs to. The tool looks up the claims"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithString("customerId",
				mcp.Required(),
				mcp.Description("The GUID that identifies the customer, as returned by list_customers, e.g. \"33ceac7d-e100-45a1-a948-096b2d09ad82\""),
			),
			mcp.WithOutputSchema[handlers.GetCustomerResult](),
		),
		Handler: handlers.GetCustomer,
	}
}
