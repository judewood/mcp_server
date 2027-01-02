// Package resources defines the MCP resources this server offers.
package resources

import (
	"context"
	"embed"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

//go:embed policies/*.md
var files embed.FS

// Register adds every resource to the server. Policies are the same for every
// user, so reading them needs no username.
func Register(s *server.MCPServer) {
	s.AddResources(
		policy("cancel-order", "Cancel order policy", "When an order can be cancelled"),
		policy("returns", "Returns policy", "When products can be returned"),
	)
}

// policy serves policies/<id>.md as policy://<id>. It panics if there is no such
// file, so a mistake here stops the server from starting.
func policy(id, name, description string) server.ServerResource {
	const mimeType = "text/markdown"
	uri := "policy://" + id
	text, err := files.ReadFile("policies/" + id + ".md")
	if err != nil {
		panic(err)
	}
	return server.ServerResource{
		Resource: mcp.NewResource(uri, name, mcp.WithResourceDescription(description), mcp.WithMIMEType(mimeType)),
		Handler: func(context.Context, mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			return []mcp.ResourceContents{mcp.TextResourceContents{URI: uri, MIMEType: mimeType, Text: string(text)}}, nil
		},
	}
}
