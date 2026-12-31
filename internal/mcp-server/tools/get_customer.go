package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"
	"mcp-server-one/internal/mcp-server/users"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func getCustomer() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("get_customer",
			mcp.WithDescription("Get a customer's details. The user must exist, hold all of the supplied claims, which must include CSM or CSM Supervisor. With CSM Supervisor any customer can be viewed; with CSM the user must be an account manager for the customer. Verification is done by this tool, so verify_user does not need to be called first"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithArray("claims",
				mcp.Required(),
				mcp.Description("The claims the user must hold; all of them are required, and at least one must be CSM or CSM Supervisor"),
				mcp.WithStringEnumItems(users.AllClaims),
				mcp.MinItems(1),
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
