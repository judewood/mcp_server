import { useState } from 'react'
import type { CustomerSummary, User } from './api'
import { Chat } from './Chat'
import { Customers } from './Customers'
import { Products } from './Products'
import { Login } from './Login'

export function App() {
  const [session, setSession] = useState<{ user: User; customers: CustomerSummary[] } | null>(null)

  if (!session) {
    return <Login onLogin={(user, customers) => setSession({ user, customers })} />
  }
  return (
    <>
      <header>
        <h1>Customers</h1>
        <span>{session.user.username}</span>
        <button className="secondary" onClick={() => setSession(null)}>
          Change user
        </button>
      </header>
      <main>
        <Customers user={session.user} customers={session.customers} />
        <div className="column">
          <Chat user={session.user} />
          <Products user={session.user} />
        </div>
      </main>
    </>
  )
}
