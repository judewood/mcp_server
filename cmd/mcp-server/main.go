package main

import (
	"log"
	"mcp-server-one/internal/mcp-server/tools"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer("diz-cuts-mcp-1", "0.1.0")
	tools.Register(s)

	// serve the tools over stdio for local use
	if err := server.ServeStdio(s); err != nil {
		log.Fatal(err)
	}

}
