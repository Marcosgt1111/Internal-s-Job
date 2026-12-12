import { memo } from 'react'

const columns = 44
const rows = 14

/** Onda de pontos do fundo: cada linha é uma senoide um pouco mais baixa e mais forte. */
const dots = Array.from({ length: rows * columns }, (_, index) => {
  const row = Math.floor(index / columns)
  const column = index % columns
  return {
    left: (column / (columns - 1)) * 100,
    top: 58 + row * 2.6 + 14 * Math.sin(column * 0.24 + row * 0.32),
    size: (column + row) % 5 === 0 ? 3 : 2,
    opacity: 0.3 + row * 0.043,
  }
}).filter((dot) => dot.top < 99)

export const DotWave = memo(function DotWave() {
  return (
    <div className="dots" aria-hidden="true">
      {dots.map((dot, index) => (
        <i
          key={index}
          style={{
            left: `${dot.left}%`,
            top: `${dot.top}%`,
            width: dot.size,
            height: dot.size,
            opacity: dot.opacity,
          }}
        />
      ))}
    </div>
  )
})
