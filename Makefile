.PHONY: api ui

# Build the MCP server and the API, then run the API, which starts the MCP server.
api:
	go build -o bin/mcp-service ./cmd/mcp-server
	go build -o bin/api ./cmd/api
	./bin/api

# Install packages if they have changed, then run the UI. It rebuilds as you edit.
ui: web/node_modules
	cd web && npm run dev

web/node_modules: web/package.json web/package-lock.json
	cd web && npm install
	touch web/node_modules
