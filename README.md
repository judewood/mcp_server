# build

```
go build -o bin/jude ./cmd
```


# call

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"smoke","version":"1.0"}}}' \
'{"jsonrpc":"2.0","method":"notifications/initialized"}' \
'{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
'{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_tutorials","arguments":{"query":"go"}}}' \
| ./bin/jude
```


## list the available tools

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
| ./bin/jude
```

## call a tool
```
printf '%s\n' \
'{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_tutorials","arguments":{"query":"go"}}}' \
| ./bin/jude
```

## verify a user

`verify_user` checks whether a user exists and holds **all** of the requested claims. Usernames and claims are case sensitive.

Possible claims: `CSM`, `CSM Supervisor`, `Developer`, `DevOps`. The test users are in `internal/users/users.go`.

User has every requested claim, returns `{"userFound":true,"authorised":true}`

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"verify_user","arguments":{"username":"bluebadger","claims":["Developer","DevOps"]}}}' \
| ./bin/jude
```

User exists but is missing a claim, returns `{"userFound":true,"authorised":false}`

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"verify_user","arguments":{"username":"bluebadger","claims":["Developer","CSM"]}}}' \
| ./bin/jude
```

User does not exist, returns `{"userFound":false,"authorised":false}`

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"verify_user","arguments":{"username":"nobody","claims":["CSM"]}}}' \
| ./bin/jude
```

## Add this mcp server to local Claude desktop

Navigate to `/Users/<user>/Library/Application Support/Claude/claude_desktop_config.json and add this property

Use `chmod +x /Users/jude/homeprojects/mcp1/bin/<binary file name>` to ensure the file is executable

```
  "mcpServers": {
    "<your-mcp-name>": {
      "command": "/Users/jude/homeprojects/mcp1/bin/<binary file name>"
    }
  }
```

Use `Cmd + Q` inside Claude desktop to fully close Claude adn then restart it ( may be a short delay)

If you update the binary then you need to restart Claude again

## Using the MCP service

# mcp_server
