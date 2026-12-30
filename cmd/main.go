package main

import (
	"log"
	"mcp-server-one/internal/handlers"
	"mcp-server-one/internal/users"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("diz-cuts-mcp-1", "0.1.0")

	tool := mcp.NewTool("search_tutorials",
	mcp.WithDescription("Search TutorialEdge content for tutorials matching a query"),
	mcp.WithReadOnlyHintAnnotation(true),
	mcp.WithDestructiveHintAnnotation(false),
	mcp.WithIdempotentHintAnnotation(true),
	mcp.WithOpenWorldHintAnnotation(false),
	mcp.WithString("query",
		mcp.Required(),
		mcp.Description(`The search term, e.g. "go agents"`),
	),
)

	s.AddTool(tool, handlers.Handler)

	verifyUserTool := mcp.NewTool("verify_user",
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
	)

	s.AddTool(verifyUserTool, handlers.VerifyUser)

	// serve the tool over stdio for local use
	if err := server.ServeStdio(s); err != nil {
		log.Fatal(err)
	}


}
