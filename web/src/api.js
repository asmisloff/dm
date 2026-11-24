// Sends the player's answer; resolves to { correct, hasMore }, where hasMore tells
// whether a question remains.
export async function submitAnswer(answer) {
  const res = await fetch('/api/answer', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answer }),
  })
  if (!res.ok) {
    throw new Error(`${res.status} ${res.statusText}`)
  }
  return res.json()
}
