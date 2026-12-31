package handlers

import (
	"context"
	"mcp-server-one/internal/mcp-server/dataLayer/products"

	"github.com/mark3labs/mcp-go/mcp"
)

type ProductDetails struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Price   int    `json:"price"` // pence
	Image   string `json:"image"`
	InStock bool   `json:"inStock"`
	Stock   *int   `json:"stock,omitempty"` // staff only
}

type ListProductsResult struct {
	UserFound  bool             `json:"userFound"`
	Authorised bool             `json:"authorised"`
	Reason     string           `json:"reason,omitempty"`
	CanOrder   bool             `json:"canOrder"`
	Products   []ProductDetails `json:"products"`
}

// ListProducts returns every product, for anyone who can view customers. Only
// staff see exact stock levels.
func ListProducts(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	username, err := request.RequireString("username")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	user, found, authorised, reason := viewer(username)
	result := ListProductsResult{
		UserFound:  found,
		Authorised: authorised,
		Reason:     reason,
		CanOrder:   canOrder(user),
		Products:   []ProductDetails{}, // encode as [] rather than null
	}
	if authorised {
		for _, p := range products.All() {
			details := ProductDetails{ID: p.ID, Name: p.Name, Price: p.Price, Image: p.Image, InStock: p.Stock > 0}
			if isStaffViewer(user) {
				details.Stock = &p.Stock
			}
			result.Products = append(result.Products, details)
		}
	}
	return mcp.NewToolResultJSON(result)
}
