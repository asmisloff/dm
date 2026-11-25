import { useEffect, useState } from 'react'
import { fetchState, submitAnswer } from './api.js'

// The quiz is assumed to have a question at startup, so the field is shown until the server says otherwise.
const initialState = { hasMore: true, solved: [] }

export default function App() {
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')
  const [quiz, setQuiz] = useState(initialState)

  useEffect(() => {
    fetchState()
      .then(setQuiz)
      .catch((err) => setMessage(err.message))
  }, [])

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      const res = await submitAnswer(answer)
      setQuiz({ hasMore: res.hasMore, solved: res.solved })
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
      {quiz.solved.length > 0 && (
        <div className="solved">
          {quiz.solved.map((item, i) => (
            <input key={i} value={item} disabled />
          ))}
        </div>
      )}
      {quiz.hasMore && (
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
