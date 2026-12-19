import { levelBars, type Dashboard } from '../lib/dashboard'

const maxHeight = 130

/** Quantas pessoas há em cada nível, do júnior ao especialista. */
export function LevelChart({ counts }: { counts: Dashboard['levels'] }) {
  const bars = levelBars(counts)
  return (
    <div
      className="bars"
      role="img"
      aria-label={`Pessoas por nível: ${bars.map(({ label, count }) => `${label} ${count}`).join(', ')}`}
      style={{ gridTemplateColumns: `repeat(${bars.length}, minmax(0, 1fr))` }}
    >
      {bars.map(({ level, label, count, share }) => (
        <div key={level}>
          <span className="v">{count}</span>
          <div className="b" style={{ height: Math.round(share * maxHeight) }} />
          <span className="k">{label}</span>
        </div>
      ))}
    </div>
  )
}
