// Package tools defines the MCP tools this server offers.
package tools

import "github.com/mark3labs/mcp-go/server"

// Register adds every tool to the server.
func Register(s *server.MCPServer) {
	s.AddTools(
		getCustomer(),
		listCustomers(),
		listProducts(),
		createOrder(),
		checkRefund(),
		cancelOrder(),
	)
}
