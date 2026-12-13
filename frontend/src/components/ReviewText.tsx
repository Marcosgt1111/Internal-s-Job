import type { Review } from '../lib/employees'

/** Textos de um feedback. Os opcionais que ficaram em branco não aparecem. */
export function ReviewText({ review }: { review: Review }) {
  const parts = [
    { label: 'Entregas', text: review.deliveries },
    { label: 'Pontos fortes', text: review.strengths },
    { label: 'A desenvolver', text: review.improvements },
  ].filter((part) => part.text)
  return (
    <dl className="quotes">
      {parts.map(({ label, text }) => (
        <div className="quote" key={label}>
          <dt>{label}</dt>
          <dd>{text}</dd>
        </div>
      ))}
    </dl>
  )
}
