import { useState } from 'react'
import type { CustomerSummary, User } from './api'
import { Chat } from './Chat'
import { Customers } from './Customers'
import { Products } from './Products'
import { Login } from './Login'

export function App() {
  const [session, setSession] = useState<{ user: User; customers: CustomerSummary[] } | null>(null)
  // Increased when orders or stock may have changed, to load them again.
  const [refreshCount, setRefreshCount] = useState(0)
  const refresh = () => setRefreshCount((n) => n + 1)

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
        <Customers user={session.user} customers={session.customers} refreshCount={refreshCount} />
        <div className="column">
          <Chat user={session.user} onReply={refresh} />
          <Products user={session.user} refreshCount={refreshCount} onOrder={refresh} />
        </div>
      </main>
    </>
  )
}
