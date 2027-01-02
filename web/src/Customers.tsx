import { useEffect, useState } from 'react'
import { errorText, getCustomer, pounds, type Customer, type CustomerSummary, type User } from './api'

type Props = { user: User; customers: CustomerSummary[]; refreshCount: number }

export function Customers({ user, customers, refreshCount }: Props) {
  const [selectedId, setSelectedId] = useState<string | null>(
    customers.length === 1 ? customers[0].id : null,
  )

  return (
    <section className="panel" aria-label="Customer list">
      <h2>Customers ({customers.length})</h2>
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
            {c.id === selectedId && <Details user={user} id={c.id} refreshCount={refreshCount} />}
          </li>
        ))}
      </ul>
    </section>
  )
}

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' })
}

function Details({ user, id, refreshCount }: { user: User; id: string; refreshCount: number }) {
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
  }, [user, id, refreshCount])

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
      {customer.accountManagers && (
        <>
          <dt>Account managers</dt>
          <dd>{customer.accountManagers.join(', ')}</dd>
        </>
      )}
      <dt>ID</dt>
      <dd>{customer.id}</dd>
      <dt>Orders ({customer.orders.length})</dt>
      {customer.orders.map((order) => (
        <dd key={order.id} className="order">
          <div className="dates">
            <span>Ordered {formatDate(order.orderDate)}</span>
            {order.cancelledDate ? (
              <strong>Cancelled {formatDate(order.cancelledDate)}</strong>
            ) : (
              <span>{order.dispatchDate ? `Dispatched ${formatDate(order.dispatchDate)}` : 'Not dispatched'}</span>
            )}
            {order.paymentDate ? (
              <span>Paid {formatDate(order.paymentDate)}</span>
            ) : (
              <span className="unpaid">Not paid</span>
            )}
          </div>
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
