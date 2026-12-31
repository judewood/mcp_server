import { useEffect, useState } from 'react'
import { errorText, getCustomer, type Customer, type CustomerSummary, type User } from './api'

type Props = { user: User; customers: CustomerSummary[] }

export function Customers({ user, customers }: Props) {
  const [selectedId, setSelectedId] = useState<string | null>(null)

  return (
    <section className="panel" aria-label="Customer list">
      <h2>Your customers ({customers.length})</h2>
      {customers.length === 0 && <p>You have no customers to view.</p>}
      <ul className="customers">
        {customers.map((c) => (
          <li key={c.id}>
            <button
              className="row"
              aria-expanded={c.id === selectedId}
              onClick={() => setSelectedId(c.id === selectedId ? null : c.id)}
            >
              {c.name}
            </button>
            {c.id === selectedId && <Details user={user} id={c.id} />}
          </li>
        ))}
      </ul>
    </section>
  )
}

const currency = new Intl.NumberFormat('en-GB', { style: 'currency', currency: 'GBP' })

function pounds(pence: number) {
  return currency.format(pence / 100)
}

function Details({ user, id }: { user: User; id: string }) {
  const [customer, setCustomer] = useState<Customer | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let current = true
    getCustomer(user, id).then(
      (c) => current && setCustomer(c),
      (e) => current && setError(errorText(e)),
    )
    return () => {
      current = false
    }
  }, [user, id])

  if (error) {
    return (
      <p role="alert" className="error">
        {error}
      </p>
    )
  }
  if (!customer) return <p className="details">Loading…</p>
  return (
    <dl className="details">
      <dt>Contact</dt>
      <dd>
        <a href={`mailto:${customer.contactEmail}`}>{customer.contactEmail}</a>
      </dd>
      <dt>Account managers</dt>
      <dd>{customer.accountManagers.join(', ')}</dd>
      <dt>ID</dt>
      <dd>{customer.id}</dd>
      <dt>Orders ({customer.orders.length})</dt>
      {customer.orders.map((order) => (
        <dd key={order.id} className="order">
          <small>{order.id}</small>
          <ul>
            {order.items.map((item) => (
              <li key={item.productId}>
                <span aria-hidden="true">{item.image}</span>
                <span>
                  {item.quantity} × {item.name}
                </span>
                <span>{pounds(item.price * item.quantity)}</span>
              </li>
            ))}
          </ul>
          <strong>Total {pounds(order.total)}</strong>
        </dd>
      ))}
    </dl>
  )
}
