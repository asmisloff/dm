// Sends the player's answer; resolves to true when it was correct.
export async function submitAnswer(answer) {
  const res = await fetch('/api/answer', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answer }),
  })
  if (!res.ok) {
    throw new Error(`${res.status} ${res.statusText}`)
  }
  const data = await res.json()
  return data.correct
}
