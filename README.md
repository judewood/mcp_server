# mcp_server

A small MCP server in Go, served over stdio. It checks what a user is authorised to do and returns customer details to those allowed to see them.

**Prototype only:** users and customers are hardcoded test data, and the username is taken on trust. Add a real login before using real data.

## Tools

| Tool | Inputs | Returns |
|---|---|---|
| `verify_user` | `username`, `claims` | Whether the user exists and holds **all** of the claims |
| `list_customers` | `username`, `claims` | `id` and `name` of each customer the user can view |
| `get_customer` | `username`, `claims`, `customerId` (GUID) | The customer's details |

Claims: `CSM`, `CSM Supervisor`, `Developer`, `DevOps`. Usernames and claims are case sensitive.

The customer tools run the `verify_user` check themselves, then apply these rules to the claims supplied:

- `CSM Supervisor` can view every customer
- `CSM` can view only customers they are an account manager for
- no other claim allows viewing customers

If a check fails, `authorised` is `false`, `reason` says why (customer tools only) and no customer details are returned.

## Code layout

- `cmd/main.go`: starts the server
- `internal/mcp-server/tools`: tool definitions; add new tools to `Register` in `tools.go`
- `internal/mcp-server/handlers`: code that runs when a tool is called, including the access rules
- `internal/mcp-server/users`, `internal/mcp-server/customers`: test data and lookups

## Build

```
go build -o bin/jude ./cmd
```

## Example calls

Each response also repeats the result as text; only `structuredContent` is shown here.

### List the tools

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":1,"method":"tools/list"}' \
| ./bin/jude
```

### verify_user

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"verify_user","arguments":{"username":"bluebadger","claims":["Developer","DevOps"]}}}' \
| ./bin/jude
```

```json
{
  "userFound": true,
  "authorised": true
}
```

### list_customers

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_customers","arguments":{"username":"quietotter","claims":["CSM"]}}}' \
| ./bin/jude
```

```json
{
  "userFound": true,
  "authorised": true,
  "customers": [
    {
      "id": "88a23c96-567e-4a03-962c-b9e85f21dbf3",
      "name": "Bramble Foods"
    },
    {
      "id": "dfcffa2f-5877-4b71-a074-86686649baa3",
      "name": "Glimmer Cosmetics"
    },
    {
      "id": "6cb71d83-3096-4fcb-9d91-1aea506a6523",
      "name": "Lavender Lane"
    },
    {
      "id": "5094e6ee-fff7-462d-9894-389cb467b793",
      "name": "Orchard Baby"
    }
  ]
}
```

### get_customer

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_customer","arguments":{"username":"swiftfalcon","claims":["CSM"],"customerId":"33ceac7d-e100-45a1-a948-096b2d09ad82"}}}' \
| ./bin/jude
```

```json
{
  "userFound": true,
  "authorised": true,
  "customer": {
    "id": "33ceac7d-e100-45a1-a948-096b2d09ad82",
    "name": "Acorn Skincare",
    "contactEmail": "hello@acorn-skincare.example",
    "accountManagers": [
      "swiftfalcon"
    ]
  }
}
```

## Add to Claude Desktop

Add this to `/Users/<user>/Library/Application Support/Claude/claude_desktop_config.json`:

```
  "mcpServers": {
    "<your-mcp-name>": {
      "command": "<path to this repo>/bin/jude"
    }
  }
```

Then quit Claude Desktop fully with `Cmd + Q` and reopen it. Do the same each time you rebuild the binary.
