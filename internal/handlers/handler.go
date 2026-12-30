package handlers

import (
	"context"
	"mcp-server-one/internal/models"
	"strings"

	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

func Handler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	matches := search(query)

	if len(matches) == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No results found for %q.", query)), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "found %d tutorials for %q:\n\n", len(matches), query)
	for _, t := range matches {
		fmt.Fprintf(&b, "- %s\n  %s\n", t.Title, t.URL)
	}

	return mcp.NewToolResultText(b.String()), nil
}

func search(query string) []models.Tutorial {
	q := strings.ToLower(query)
	var out []models.Tutorial
	for _, t := range models.Catalog {
		if strings.Contains(strings.ToLower(t.Title), q) {
			out = append(out, t)
			continue
		}
		for _, tag := range t.Tags {
			if strings.Contains(strings.ToLower(tag), q) {
				out = append(out, t)
				break
			}
		}
	}
	return out
}