import { useEffect, useState } from 'react'
import { errorText, listProducts, pounds, type Product, type User } from './api'

export function Products({ user }: { user: User }) {
  const [products, setProducts] = useState<Product[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let current = true
    listProducts(user).then(
      (p) => current && setProducts(p),
      (e) => current && setError(errorText(e)),
    )
    return () => {
      current = false
    }
  }, [user])

  return (
    <section className="panel" aria-label="Products">
      <h2>Products</h2>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      {!products && !error && <p className="hint">Loading…</p>}
      {products && (
        <table>
          <thead>
            <tr>
              <th>Product</th>
              <th className="number">Price</th>
              <th className="number">Stock</th>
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
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}
