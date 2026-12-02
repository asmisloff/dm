import { useEffect, useRef, useState } from 'react'
import { fetchState, submitAnswer } from './api.js'
import Snow from './Snow.jsx'

// The quiz is assumed to have a question at startup, so the field is shown until the server says otherwise.
const initialState = { hasMore: true, slotCount: 0, solved: [] }

// Scrolls the element fully into view with minimal movement. The on-screen keyboard shrinks the visual
// viewport but not the layout one, so scrollIntoView would leave the field hidden behind the keyboard.
function revealInView(el) {
  const vv = window.visualViewport
  const viewTop = vv?.offsetTop ?? 0
  const viewBottom = viewTop + (vv?.height ?? window.innerHeight)
  const { top, bottom } = el.getBoundingClientRect()
  const margin = 16
  const delta =
    bottom > viewBottom - margin
      ? bottom - (viewBottom - margin)
      : top < viewTop + margin
        ? top - (viewTop + margin)
        : 0
  if (delta) window.scrollBy({ top: delta, behavior: 'smooth' })
}

export default function App() {
  const [answer, setAnswer] = useState('')
  const [message, setMessage] = useState('')
  const [invalid, setInvalid] = useState(false)
  const [quiz, setQuiz] = useState(initialState)
  const fieldRef = useRef(null)

  useEffect(() => {
    fetchState()
      .then(setQuiz)
      .catch((err) => setMessage(err.message))
  }, [])

  useEffect(() => {
    if (quiz.slotCount > 0 && fieldRef.current) revealInView(fieldRef.current)
  }, [quiz.slotCount, quiz.solved.length])

  async function handleSubmit(e) {
    e.preventDefault()
    try {
      const res = await submitAnswer(answer)
      setQuiz({ hasMore: res.hasMore, slotCount: res.slotCount, solved: res.solved })
      setInvalid(!res.correct)
      setMessage('')
      if (res.correct) setAnswer('')
    } catch (err) {
      setMessage(err.message)
    }
  }

  return (
    <>
      <Snow />
      <main className="card">
        {quiz.slotCount > 0 && (
          <div className="solved">
            {Array.from({ length: quiz.slotCount }, (_, i) => (
              <input
                key={i}
                className={i < quiz.solved.length ? 'filled' : undefined}
                value={quiz.solved[i] ?? ''}
                disabled
              />
            ))}
          </div>
        )}
        {quiz.hasMore && (
          <form onSubmit={handleSubmit}>
            <input
              ref={fieldRef}
              className={invalid ? 'invalid' : undefined}
              aria-invalid={invalid}
              value={answer}
              onChange={(e) => {
                setAnswer(e.target.value)
                setInvalid(false)
              }}
              placeholder="Скажи слово, друг"
              autoFocus
            />
          </form>
        )}
        {message && <p className="message">{message}</p>}
      </main>
    </>
  )
}
