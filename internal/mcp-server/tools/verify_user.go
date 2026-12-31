package tools

import (
	"mcp-server-one/internal/mcp-server/dataLayer/users"
	"mcp-server-one/internal/mcp-server/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func verifyUser() server.ServerTool {
	return server.ServerTool{
		Tool: mcp.NewTool("verify_user",
			mcp.WithDescription("Verify that the human user making a request exists and holds all of the requested claims"),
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
				mcp.Description("The claims the user must hold; all of them are required"),
				mcp.WithStringEnumItems(users.AllClaims),
				mcp.MinItems(1),
			),
			mcp.WithOutputSchema[handlers.VerifyUserResult](),
		),
		Handler: handlers.VerifyUser,
	}
}
