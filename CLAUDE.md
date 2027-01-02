# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

See [README.md](README.md) for the MCP tools, the access rules, setup and example MCP calls.

## Commands

```
make api                      # build both Go apps into bin/, then run the API on 127.0.0.1:8080
make ui                       # install packages if needed, then run the UI on localhost:5180
go build -o bin/mcp-service ./cmd/mcp-server

go vet ./... && go test ./...
go test ./internal/api/httpapi -run TestCreateOrderRefused   # one test
cd web && npm run build       # type-check and build the UI; it has no tests or linter
```

- The API only picks up Go changes when `make api` is run again. The UI reloads itself.
- The Go tests need no API key: `internal/api/httpapi` builds and runs the real MCP server and uses a fake Claude, so it covers everything but the UI.

## Architecture

`web` (React) -> `cmd/api` (HTTP) -> `cmd/mcp-server` (MCP over stdio)

The API starts the MCP server as a subprocess and is its client. The MCP server also runs on its own, for example from Claude Desktop, so it can't rely on the API for any checks.

**Access rules belong to the MCP server.** Each customer, product and order tool takes a `username`, looks up that user's claims itself and applies the rules in `handlers/customer_access.go`. It ignores any claims or customer ID the caller adds. The API and UI only show the result, so don't repeat the rules there. Fields that some users must not see, such as stock levels and account managers for `Customer` users, are left out by the MCP server, not hidden in the UI.

**The AI can't choose who it acts as.** `mcpclient.ToolsFor` removes `username` from the tool schemas that Claude sees and fills it in on every call. A new tool that acts for a user must name that input `username` to get this protection. Every tool in `tools.Register` is offered to the AI automatically.

**Policies are MCP resources.** They are Markdown files in `internal/mcp-server/resources/policies`. Claude can't read resources, so `assistant.Reply` adds every `policy://` resource to the system prompt. `handlers/check_refund.go` enforces the same rules in code, so change both together.

**The username is not verified.** It comes from the `X-Username` header, and `identity` in `httpapi.go` is the one place to add a real login.

**Data is in memory.** `internal/mcp-server/dataLayer` holds hardcoded test data, to be replaced by a database. New orders and stock changes last only as long as the MCP server process, and each process has its own copy.

**Two MCP libraries are used:** `mark3labs/mcp-go` for the server and `modelcontextprotocol/go-sdk` for the client, because the Anthropic SDK's MCP bridge needs the latter.

## Conventions

- A new MCP tool needs a definition in `internal/mcp-server/tools`, a line in `Register`, and a handler in `internal/mcp-server/handlers`. If the UI uses it too, add a method to `mcpclient` and a route to `httpapi`.
- Response types are written out separately in the MCP handlers, `mcpclient` and `web/src/api.ts`, so change all three together.
- To change the AI's instructions, add a new version to `internal/api/assistant/prompts.go` and update `SystemPromptVersion`. Don't edit old versions: the version is logged with each reply.
- Log with `logging.From(ctx)`, which adds the request ID that the UI creates and every app shares, and the user's ID once known. Never log a username. The MCP server must never write to stdout, which carries the protocol.
- Prices and totals are whole pence; only the UI and the AI's replies show pounds. Order totals are calculated, never stored.
- When access is refused, tools return a normal result with `authorised: false`, not an MCP error. Use `deny` in `customer_access.go`: it logs the real reason and gives the caller only "user does not have access", so that they can't find out which users or customers exist.
- `.env` holds the API key and is ignored by git. The MCP server is started with an empty environment so that it never receives the key.
