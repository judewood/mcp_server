import { useEffect, useRef, useState, type FormEvent } from 'react'
import { chat, errorText, type Message, type User } from './api'

// Odd, so that the trimmed conversation still starts with a user message.
const MAX_SENT = 21

type Props = { user: User; onReply: () => void }

export function Chat({ user, onReply }: Props) {
  const [messages, setMessages] = useState<Message[]>([])
  const [draft, setDraft] = useState('')
  const [error, setError] = useState('')
  const [waiting, setWaiting] = useState(false)
  const end = useRef<HTMLDivElement>(null)

  useEffect(() => {
    end.current?.scrollIntoView({ block: 'nearest' })
  }, [messages, waiting, error])

  async function submit(event: FormEvent) {
    event.preventDefault()
    const text = draft.trim()
    if (!text || waiting) return
    const conversation: Message[] = [...messages, { role: 'user', text }]
    setMessages(conversation)
    setDraft('')
    setError('')
    setWaiting(true)
    try {
      const reply = await chat(user, conversation.slice(-MAX_SENT))
      setMessages([...conversation, { role: 'assistant', text: reply }])
    } catch (e) {
      // Put the question back so it can be sent again.
      setMessages(messages)
      setDraft(text)
      setError(errorText(e))
    } finally {
      setWaiting(false)
      onReply() // the AI may have placed an order, even if its reply failed
    }
  }

  return (
    <section className="panel chat" aria-label="Ask the AI">
      <h2>Ask a question</h2>
      <div className="messages" aria-live="polite">
        {messages.length === 0 && !waiting && (
          <p className="hint">For example: which orders haven't been paid?</p>
        )}
        {messages.map((m, i) => (
          <p key={i} className={`message ${m.role}`}>
            {m.text}
          </p>
        ))}
        {waiting && <p className="hint">Thinking…</p>}
        {error && (
          <p role="alert" className="error">
            {error}
          </p>
        )}
        <div ref={end} />
      </div>
      <form onSubmit={submit}>
        <input
          aria-label="Your question"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          disabled={waiting}
          maxLength={2000}
        />
        <button disabled={waiting || !draft.trim()}>Send</button>
      </form>
    </section>
  )
}
