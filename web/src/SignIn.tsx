import { useState, type FormEvent } from 'react'
import { CLAIMS, errorText, listCustomers, type CustomerSummary, type User } from './api'

type Props = { onSignIn: (user: User, customers: CustomerSummary[]) => void }

export function SignIn({ onSignIn }: Props) {
  const [username, setUsername] = useState('')
  const [claims, setClaims] = useState<string[]>([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  function toggle(claim: string) {
    setClaims((current) =>
      current.includes(claim) ? current.filter((c) => c !== claim) : [...current, claim],
    )
  }

  async function submit(event: FormEvent) {
    event.preventDefault()
    setError('')
    setLoading(true)
    const user = { username: username.trim(), claims }
    try {
      onSignIn(user, await listCustomers(user))
    } catch (e) {
      setError(errorText(e))
      setLoading(false)
    }
  }

  return (
    <form className="panel sign-in" onSubmit={submit}>
      <h1>View customers</h1>
      <label>
        Username
        <input value={username} onChange={(e) => setUsername(e.target.value)} autoFocus autoComplete="off" />
      </label>
      <fieldset>
        <legend>Claims</legend>
        {CLAIMS.map((claim) => (
          <label key={claim} className="check">
            <input type="checkbox" checked={claims.includes(claim)} onChange={() => toggle(claim)} />
            {claim}
          </label>
        ))}
      </fieldset>
      <button disabled={loading || !username.trim() || claims.length === 0}>
        {loading ? 'Checking…' : 'Continue'}
      </button>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </form>
  )
}
