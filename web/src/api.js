async function request(url, options) {
  const res = await fetch(url, options)
  if (!res.ok) {
    throw new Error(`${res.status} ${res.statusText}`)
  }
  return res.json()
}

// Current state of the quiz on the server: { hasMore, slotCount, solved }.
export const fetchState = () => request('/api/state')

// Sends the player's answer; resolves to { correct, hasMore, slotCount, solved }.
export const submitAnswer = (answer) =>
  request('/api/answer', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ answer }),
  })
