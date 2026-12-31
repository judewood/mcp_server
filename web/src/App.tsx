import { useState } from 'react'
import type { CustomerSummary, User } from './api'
import { Chat } from './Chat'
import { Customers } from './Customers'
import { SignIn } from './SignIn'

export function App() {
  const [session, setSession] = useState<{ user: User; customers: CustomerSummary[] } | null>(null)

  if (!session) {
    return <SignIn onSignIn={(user, customers) => setSession({ user, customers })} />
  }
  return (
    <>
      <header>
        <h1>Customers</h1>
        <span>
          {session.user.username} ({session.user.claims.join(', ')})
        </span>
        <button className="secondary" onClick={() => setSession(null)}>
          Change user
        </button>
      </header>
      <main>
        <Customers user={session.user} customers={session.customers} />
        <Chat user={session.user} />
      </main>
    </>
  )
}
