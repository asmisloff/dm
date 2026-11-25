import { useMemo } from 'react'

// Falling snow behind the card. Every flake is a dot animated by CSS; the negative delay starts it mid-fall,
// so the sky is populated at once and prefers-reduced-motion can simply pause the animation.
const MAX_FLAKES = 100
const FLAKES_PER_PX = 1 / 16
const COLORS = ['#93c5fd', '#7dd3fc', '#a5b4fc']

export default function Snow() {
  const flakes = useMemo(() => {
    const count = Math.min(MAX_FLAKES, Math.round(window.innerWidth * FLAKES_PER_PX))
    return Array.from({ length: count }, () => {
      const size = 3 + Math.random() * 5
      const duration = 17 - size + Math.random() * 2
      return {
        '--left': `${Math.random() * 100}%`,
        '--size': `${size}px`,
        '--duration': `${duration}s`,
        '--delay': `${-Math.random() * duration}s`,
        '--drift': `${(Math.random() * 2 - 1) * 15}vw`,
        '--sway': `${2 + Math.random() * 3}s`,
        '--opacity': 0.35 + Math.random() * 0.5,
        color: COLORS[Math.floor(Math.random() * COLORS.length)],
      }
    })
  }, [])

  return (
    <div className="snow" aria-hidden="true">
      {flakes.map((style, i) => (
        <i key={i} className="flake" style={style} />
      ))}
    </div>
  )
}
