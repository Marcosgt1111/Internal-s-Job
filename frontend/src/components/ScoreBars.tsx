import { shortMonth, type Review } from '../lib/employees'

const maxBars = 5
const pixelsPerPoint = 28

/** Notas dos últimos feedbacks, da mais antiga para a mais recente. */
export function ScoreBars({ reviews }: { reviews: ReadonlyArray<Review> }) {
  const shown = reviews.slice(0, maxBars).reverse()
  const summary = shown.map((review) => `${review.score} em ${shortMonth(review.date)}`).join(', ')
  return (
    <div
      className="bars"
      role="img"
      aria-label={`Notas, em uma escala de 1 a 5: ${summary}`}
      style={{ gridTemplateColumns: `repeat(${maxBars}, minmax(0, 1fr))` }}
    >
      {shown.map((review) => (
        <div key={review.id}>
          <span className="v">{review.score}</span>
          <div className="b" style={{ height: review.score * pixelsPerPoint }} />
          <span className="k">{shortMonth(review.date)}</span>
        </div>
      ))}
    </div>
  )
}
