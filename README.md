# mcp_server

Lets staff look up the customers they are allowed to see, and customers look up products and view and place their own orders. There are three apps:

| App | Folder | What it does |
|---|---|---|
| MCP server | `cmd/mcp-server` | Checks what a user can access and returns customers. Go, over stdio |
| API | `cmd/api` | Serves the UI and runs the AI (Claude), which uses the MCP tools. Go |
| Web UI | `web` | Customer list and AI chat. React and TypeScript |

The API starts the MCP server itself: `web UI -> API -> MCP server`.

**Prototype only:** users and customers are hardcoded test data, and the username is taken on trust. Add a real login before using real data.

## MCP tools

| Tool | Inputs | Returns |
|---|---|---|
| `list_customers` | `username` | `id` and `name` of each customer the user can view |
| `get_customer` | `username`, `customerId` (GUID) | The customer's details and orders |
| `list_products` | `username` | Every product with its price and whether it is in stock |
| `create_order` | `username`, `items` (`productId` and `quantity`) | The new order |
| `cancel_order` | `username`, `orderId`, `reason` | The cancelled order |
| `check_refund` | `username`, `orderId`, `items` (`productId`, `quantity`, `condition`), `recommendation` | A decision, and the message to show the customer |

Claims: `CSM`, `CSM Supervisor`, `Developer`, `DevOps`, `Customer`. Usernames and claims are case sensitive.

The customer and product tools look up the user's claims themselves (in `internal/mcp-server/dataLayer/users`), then apply these rules:

- `CSM Supervisor` can view every customer
- `CSM` can view only customers they are an account manager for
- `Customer` can view only the customer they belong to, without its account managers
- all three can view products, but `Customer` sees only whether each is in stock, not how many
- only `Customer` can place, cancel and refund orders, always for the customer they belong to
- no other claim allows viewing customers or products

Prices and totals are in pence (`850` is £8.50), and each order's total is worked out from current product prices. An order's `dispatchDate` is `null` until it is dispatched, its `paymentDate` is `null` until the customer pays, and its `cancelledDate` is `null` unless it is cancelled.

New orders are dated today, unpaid, and take the products from stock. They are kept in memory, so they are lost when the API restarts, and Claude Desktop, which runs its own copy of the server, does not see them.

If access is refused, every tool returns only `authorised: false` and "user does not have access", whatever the cause. The MCP server logs the real reason as `access denied`.

## Policies

The MCP server publishes these as resources. The API includes them all in the AI's instructions, because Claude can only call tools, not read MCP resources.

| Resource | Covers |
|---|---|
| `policy://cancel-order` | When an order can be cancelled |
| `policy://returns` | When products can be returned |

To change one, edit its file in `internal/mcp-server/resources/policies`. To add one, create a file there and add a line to `Register` in `resources.go`.

## Cancellations and refunds

If an order has been neither paid for nor dispatched, there is nothing to refund, so the AI cancels it with `cancel_order`. The MCP server logs the reason the AI gives, as `order cancelled`.

The AI passes every other cancellation or return to `check_refund`, and shows the customer the message it returns. The tool decides from the order itself. It takes only the condition of the products from the customer's word, and the AI's `recommendation` (`ALLOW`, `REFUSE` or `UNSURE`) can only make the decision stricter.

| Order | Decision |
|---|---|
| Already cancelled | `REFUSED` |
| Dispatched but not paid | `CONTACT_SUPPORT` |
| Neither paid nor dispatched | None: the AI is told to use `cancel_order` |
| Paid, not dispatched, whole order | `CANCELLED`: the order is cancelled and its products go back into stock |
| Paid, not dispatched, part of the order | `CONTACT_SUPPORT` |
| Dispatched, allowed by the returns policy | `RETURN_APPROVED`, with who pays the postage |
| Dispatched, not allowed by the returns policy | `REFUSED` |
| Dispatched but not received | `CONTACT_SUPPORT` |
| Would be allowed, but the AI doesn't recommend it | `CONTACT_SUPPORT` |

No money is refunded, as there is no payment system, and approved returns aren't recorded. The rules are in `internal/mcp-server/handlers/check_refund.go`, so if you change a policy, change them too.

## Code layout

- `cmd/mcp-server`, `cmd/api`: start each Go app
- `internal/mcp-server/tools`: tool definitions; add new tools to `Register` in `tools.go`
- `internal/mcp-server/resources`: the policies, and their resource definitions
- `internal/mcp-server/handlers`: code that runs when a tool is called, including the access rules
- `internal/mcp-server/dataLayer/users`, `customers`, `products`, `orders`: test data and lookups
- `internal/api/httpapi`: HTTP routes; `identity` is where a real login would go
- `internal/api/assistant`: the AI; its instructions are in `prompts.go`, one entry per version
- `internal/api/mcpclient`: runs the MCP server and calls its tools
- `internal/logging`: JSON logs and request IDs, used by both Go apps
- `web/src`: the UI

## Run the app

The AI chat needs access to Claude, which is billed to your Anthropic account. The customer list works without it.

Copy the example settings file, then add your [Anthropic API key](https://platform.claude.com/settings/keys) to `.env`:

```
cp .env.example .env
```

`.env` is ignored by git, so never put the key in any other file. Restart the API after changing it.

In one terminal, start the API:

```
make api
```

In another, start the UI (needs Node 22.12 or later):

```
make ui
```

Open http://localhost:5180 and enter a username, for example `swiftfalcon` (CSM) or `luckyheron` (CSM Supervisor) or `acornbuyer` (Customer).

The AI acts only as the signed-in user: the API fills in the username on every tool call, and the AI can't change it.

The AI is for general questions. Each one is limited to 5 calls to Claude, 4,000 output tokens per call and about 40,000 tokens in total; past that, the user is told to contact the support team. The limits are in `internal/api/assistant/assistant.go`.

These can also be set in `.env`:

| Setting | Default |
|---|---|
| `API_ADDR` | `127.0.0.1:8080` |
| `MCP_SERVER_PATH` | `./bin/mcp-service` |

## Logs

Both Go apps log JSON to the terminal running `make api`. The UI creates a request ID for each call, which the API passes on to the MCP server, so you can follow one request through both by its `requestId`. Logs identify users by `userId`, not username (`unknown` if there is no such user). API lines written before the user is checked have no `userId`, but the MCP server's line with the same `requestId` does. Logs include what users type and the AI's replies.

Each call to Claude logs `ai call`, with how long it took, its tokens and why Claude stopped. Each chat question then logs `ai tokens used`: the total input and output tokens for every call to Claude it took, and the models used. It includes how many input and output tokens are left in your Claude rate limit, which refills continually. If a question reaches a limit, `ai limit reached` says which, with any incomplete answer.

## Test

```
go test ./...
cd web && npm run build
```

The Go tests use a stand-in for Claude, so they need no key and cost nothing.

## Example MCP calls

Each response also repeats the result as text; only `structuredContent` is shown here.

### List the tools

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":1,"method":"tools/list"}' \
| ./bin/mcp-service
```

### list_customers

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_customers","arguments":{"username":"swiftfalcon"}}}' \
| ./bin/mcp-service
```

```json
{
  "authorised": true,
  "customers": [
    {
      "id": "33ceac7d-e100-45a1-a948-096b2d09ad82",
      "name": "Acorn Skincare"
    },
    {
      "id": "2e092d40-7c0e-485a-9961-e9b6ff1b0048",
      "name": "Ember Fragrances"
    },
    {
      "id": "1e331c87-099e-4896-9444-2271bed8dc07",
      "name": "Juniper Drinks"
    },
    {
      "id": "5094e6ee-fff7-462d-9894-389cb467b793",
      "name": "Orchard Baby"
    },
    {
      "id": "ddc17417-e7a7-4944-b321-dae9b067cb3d",
      "name": "Thistle Laundry"
    }
  ]
}
```

### get_customer

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_customer","arguments":{"username":"swiftfalcon","customerId":"33ceac7d-e100-45a1-a948-096b2d09ad82"}}}' \
| ./bin/mcp-service
```

```json
{
  "authorised": true,
  "customer": {
    "id": "33ceac7d-e100-45a1-a948-096b2d09ad82",
    "name": "Acorn Skincare",
    "contactEmail": "hello@acorn-skincare.example",
    "accountManagers": [
      "swiftfalcon"
    ],
    "orders": [
      {
        "id": "2abdb0dc-d2b6-466f-b5fe-4ae479684fa9",
        "orderDate": "2026-11-29",
        "dispatchDate": null,
        "paymentDate": "2026-12-17",
        "cancelledDate": null,
        "items": [
          {
            "productId": "a138a8a3-8200-43a2-b160-4d91aeebf14a",
            "name": "Tea Selection",
            "image": "🍵",
            "price": 925,
            "quantity": 20
          }
        ],
        "total": 18500
      },
      {
        "id": "01eaa039-aa21-46ff-a199-d305698758aa",
        "orderDate": "2026-07-15",
        "dispatchDate": "2026-07-20",
        "paymentDate": "2026-08-13",
        "cancelledDate": null,
        "items": [
          {
            "productId": "118d4f99-12f6-42e4-8341-bb6db3508ec7",
            "name": "Soap Bar",
            "image": "🧼",
            "price": 399,
            "quantity": 10
          }
        ],
        "total": 3990
      }
    ]
  }
}
```

### check_refund

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"check_refund","arguments":{"username":"acornbuyer","orderId":"2abdb0dc-d2b6-466f-b5fe-4ae479684fa9","items":[{"productId":"a138a8a3-8200-43a2-b160-4d91aeebf14a","quantity":20,"condition":"NOT_RECEIVED"}],"recommendation":"ALLOW"}}}' \
| ./bin/mcp-service
```

```json
{
  "authorised": true,
  "decision": "CANCELLED",
  "message": "Your order has been cancelled."
}
```

### cancel_order

This order has been paid for, so it is not cancelled. When an order is cancelled, the response includes it.

```
printf '%s\n' \
'{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"cancel_order","arguments":{"username":"acornbuyer","orderId":"2abdb0dc-d2b6-466f-b5fe-4ae479684fa9","reason":"Ordered by mistake"}}}' \
| ./bin/mcp-service
```

```json
{
  "authorised": true,
  "reason": "the order has been paid for, so use check_refund instead"
}
```

## Add to Claude Desktop

Add this to `/Users/<user>/Library/Application Support/Claude/claude_desktop_config.json`:

```
  "mcpServers": {
    "<your-mcp-name>": {
      "command": "<path to this repo>/bin/mcp-service"
    }
  }
```

Then quit Claude Desktop fully with `Cmd + Q` and reopen it. Do the same each time you rebuild the binary.
