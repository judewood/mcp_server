package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"
	"mcp-server-one/internal/mcp-server/users"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func listCustomers() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("list_customers",
			mcp.WithDescription("List the ID and name of each customer the user can view. Use this to find the customerId that get_customer needs. The user must exist and hold all of the supplied claims, which must include CSM or CSM Supervisor. CSM Supervisor lists every customer; CSM lists only those the user is an account manager for. Verification is done by this tool, so verify_user does not need to be called first"),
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
			mcp.WithOutputSchema[handlers.ListCustomersResult](),
		),
		Handler: handlers.ListCustomers,
	}
}
