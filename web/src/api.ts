export type User = { username: string }
export type CustomerSummary = { id: string; name: string }
export type OrderItem = { productId: string; name: string; image: string; price: number; quantity: number }
export type Order = {
  id: string
  orderDate: string
  dispatchDate: string | null // null if not dispatched yet
  paymentDate: string | null // null if not paid yet
  cancelledDate: string | null // null unless cancelled
  items: OrderItem[]
  total: number
}
export type Customer = CustomerSummary & { contactEmail: string; accountManagers?: string[]; orders: Order[] }
export type Product = {
  id: string
  name: string
  price: number
  image: string
  inStock: boolean
  stock?: number // staff only
}
export type Message = { role: 'user' | 'assistant'; text: string }

async function request<T>(user: User, path: string, init: RequestInit = {}): Promise<T> {
  let response: Response
  try {
    response = await fetch(`/api${path}`, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        // Links this request to its logs in the API and the MCP server.
        'X-Request-ID': crypto.randomUUID(),
        // Not a real login: the API takes this on trust for now.
        'X-Username': encodeURIComponent(user.username),
      },
    })
  } catch {
    throw new Error('Could not reach the API')
  }
  const body = await response.json().catch(() => null)
  if (!response.ok || body === null) {
    throw new Error(body?.error ?? 'The API is not responding. Is it running?')
  }
  return body
}

export async function listCustomers(user: User) {
  return (await request<{ customers: CustomerSummary[] }>(user, '/customers')).customers
}

export async function getCustomer(user: User, id: string) {
  return (await request<{ customer: Customer }>(user, `/customers/${encodeURIComponent(id)}`)).customer
}

export function listProducts(user: User) {
  return request<{ products: Product[]; canOrder: boolean }>(user, '/products')
}

export async function createOrder(user: User, items: { productId: string; quantity: number }[]) {
  const init = { method: 'POST', body: JSON.stringify({ items }) }
  return (await request<{ order: Order }>(user, '/orders', init)).order
}

export async function chat(user: User, messages: Message[]) {
  const init = { method: 'POST', body: JSON.stringify({ messages }) }
  return (await request<{ reply: string }>(user, '/chat', init)).reply
}

const currency = new Intl.NumberFormat('en-GB', { style: 'currency', currency: 'GBP' })

export function pounds(pence: number) {
  return currency.format(pence / 100)
}

export function errorText(error: unknown) {
  return error instanceof Error ? error.message : 'Something went wrong'
}
