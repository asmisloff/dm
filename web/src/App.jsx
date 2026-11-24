import { useState } from 'react'
import { submitAnswer } from './api.js'

export default function App() {
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')
  // The quiz is assumed to have a question at startup, so the field stays until the server says otherwise.
  const [hasMore, setHasMore] = useState(true)

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      const res = await submitAnswer(answer)
      setHasMore(res.hasMore)
      if (res.correct) {
        setAnswer('')
        setMessage('')
      } else {
        setMessage('Неправильно')
      }
    } catch (err) {
      setMessage(err.message)
    }
  }

  return (
    <main className="card">
      {hasMore && (
        <form onSubmit={handleSubmit}>
          <input
            value={answer}
            onChange={(e) => setAnswer(e.target.value)}
            placeholder="Ответ"
            autoFocus
          />
        </form>
      )}
      {message && <p className="message">{message}</p>}
    </main>
  )
}
