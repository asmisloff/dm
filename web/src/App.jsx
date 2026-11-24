import { useState } from 'react'
import { submitAnswer } from './api.js'

export default function App() {
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      if (await submitAnswer(answer)) {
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
      <form onSubmit={handleSubmit}>
        <input
          value={answer}
          onChange={(e) => setAnswer(e.target.value)}
          placeholder="Ответ"
          autoFocus
        />
      </form>
      {message && <p className="message">{message}</p>}
    </main>
  )
}
