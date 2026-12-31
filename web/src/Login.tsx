import { useState, type FormEvent } from 'react'
import { errorText, listCustomers, type CustomerSummary, type User } from './api'

type Props = { onLogin: (user: User, customers: CustomerSummary[]) => void }

export function Login({ onLogin }: Props) {
  const [username, setUsername] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  async function submit(event: FormEvent) {
    event.preventDefault()
    setError('')
    setLoading(true)
    const user = { username: username.trim() }
    try {
      onLogin(user, await listCustomers(user))
    } catch (e) {
      setError(errorText(e))
      setLoading(false)
    }
  }

  return (
    <form className="panel login" onSubmit={submit}>
      <h1>Login</h1>
      <label>
        Username
        <input value={username} onChange={(e) => setUsername(e.target.value)} autoFocus autoComplete="off" />
      </label>
      <button disabled={loading || !username.trim()}>
        {loading ? 'Checking…' : 'Log in'}
      </button>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </form>
  )
}
