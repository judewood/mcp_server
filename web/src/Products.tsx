import { useEffect, useState, type FormEvent } from 'react'
import { createOrder, errorText, listProducts, pounds, type Product, type User } from './api'

const MAX_QUANTITY = 100

type Props = { user: User; refreshCount: number; onOrder: () => void }

export function Products({ user, refreshCount, onOrder }: Props) {
  const [products, setProducts] = useState<Product[] | null>(null)
  const [canOrder, setCanOrder] = useState(false)
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [error, setError] = useState('')
  const [placed, setPlaced] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    let current = true
    listProducts(user).then(
      (result) => {
        if (!current) return
        setProducts(result.products)
        setCanOrder(result.canOrder)
      },
      (e) => current && setError(errorText(e)),
    )
    return () => {
      current = false
    }
  }, [user, refreshCount])

  const items = (products ?? [])
    .filter((p) => p.inStock && quantities[p.id] > 0)
    .map((p) => ({ productId: p.id, quantity: quantities[p.id], cost: p.price * quantities[p.id] }))
  const total = items.reduce((sum, item) => sum + item.cost, 0)

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (saving) return
    setError('')
    setPlaced('')
    setSaving(true)
    try {
      const order = await createOrder(
        user,
        items.map(({ productId, quantity }) => ({ productId, quantity })),
      )
      setQuantities({})
      setPlaced(`Order placed: ${pounds(order.total)}`)
      onOrder()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="panel" aria-label="Products">
      <form onSubmit={submit}>
        <div className="products-header">
          <h2>Products</h2>
          {canOrder && (
            <div className="place-order">
              <strong>Total {pounds(total)}</strong>
              <button disabled={saving || items.length === 0}>{saving ? 'Placing…' : 'Place order'}</button>
            </div>
          )}
        </div>
        {error && (
          <p role="alert" className="error">
            {error}
          </p>
        )}
        <p role="status" className="status">
          {placed}
        </p>
        {!products && !error && <p className="hint">Loading…</p>}
        {products && (
          <table>
            <thead>
              <tr>
                <th>Product</th>
                <th className="number">Price</th>
                <th className="number">Stock</th>
                {canOrder && <th className="number">Quantity</th>}
              </tr>
            </thead>
            <tbody>
              {products.map((p) => (
                <tr key={p.id}>
                  <td>
                    <span aria-hidden="true">{p.image}</span> {p.name}
                  </td>
                  <td className="number">{pounds(p.price)}</td>
                  <td className="number">{p.inStock ? (p.stock ?? 'In stock') : 'Out of stock'}</td>
                  {canOrder && (
                    <td className="number">
                      {p.inStock && (
                        <input
                          type="number"
                          className="quantity"
                          aria-label={`Quantity of ${p.name}`}
                          min={0}
                          max={MAX_QUANTITY}
                          disabled={saving}
                          value={quantities[p.id] || ''}
                          onChange={(e) => setQuantities({ ...quantities, [p.id]: e.target.valueAsNumber || 0 })}
                        />
                      )}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </form>
    </section>
  )
}
