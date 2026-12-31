import { useState } from 'react'
import type { CustomerSummary, User } from './api'
import { Chat } from './Chat'
import { Customers } from './Customers'
import { Products } from './Products'
import { Login } from './Login'

export function App() {
  const [session, setSession] = useState<{ user: User; customers: CustomerSummary[] } | null>(null)
  // Increased when orders or stock may have changed, to load them again.
  const [version, setVersion] = useState(0)
  const refresh = () => setVersion((v) => v + 1)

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
        <Customers user={session.user} customers={session.customers} version={version} />
        <div className="column">
          <Chat user={session.user} onReply={refresh} />
          <Products user={session.user} version={version} onOrder={refresh} />
        </div>
      </main>
    </>
  )
}
