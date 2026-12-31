package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func listCustomers() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("list_customers",
			mcp.WithDescription("List the ID and name of each customer the user can view. Use this to find the customerId that get_customer needs. The CSM Supervisor claim lists every customer; CSM lists those the user is an account manager for; Customer lists only the one the user belongs to. The tool looks up the claims, so verify_user does not need to be called first"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithOutputSchema[handlers.ListCustomersResult](),
		),
		Handler: handlers.ListCustomers,
	}
}
