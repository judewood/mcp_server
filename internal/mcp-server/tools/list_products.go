package tools

import (
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func listProducts() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("list_products",
			mcp.WithDescription("List every product with its price in pence, so 850 is £8.50, and whether it is in stock. Exact stock levels are included only for staff. The user must hold the CSM, CSM Supervisor or Customer claim, which this tool looks up, so verify_user does not need to be called first"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithIdempotentHintAnnotation(true),
			mcp.WithOpenWorldHintAnnotation(false),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("The username of the person making the request"),
			),
			mcp.WithOutputSchema[handlers.ListProductsResult](),
		),
		Handler: handlers.ListProducts,
	}
}
