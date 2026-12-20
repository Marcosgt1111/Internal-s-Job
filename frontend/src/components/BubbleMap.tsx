import { bubblesOf, othersKey } from '../lib/bubbles'
import { cx } from '../lib/classes'
import { peopleCount } from '../lib/employees'
import type { Department } from '../lib/organization'

/** Diâmetro, em % do quadro, a partir do qual o nome cabe no círculo. */
const minLabelSize = 24

type BubbleMapProps = {
  departments: Department[]
  /** Departamento em destaque na lista ao lado. */
  activeId: number | undefined
}

/** Tamanho dos departamentos em círculos. A lista ao lado traz os mesmos dados em texto. */
export function BubbleMap({ departments, activeId }: BubbleMapProps) {
  const bubbles = bubblesOf(departments)
  const active = departments.find(({ id, people }) => id === activeId && people > 0)
  const activeKey = active && (bubbles.find(({ key }) => key === String(active.id))?.key ?? othersKey)
  const summary = bubbles.map(({ label, people }) => `${label}, ${peopleCount(people)}`).join('; ')

  return (
    <div
      className={cx('bubbles', activeKey && 'has-active')}
      role="img"
      aria-label={summary ? `Pessoas por departamento: ${summary}` : 'Nenhum departamento com pessoas'}
    >
      {bubbles.map(({ key, label, people, x, y, size }, index) => (
        <div
          key={key}
          className={cx('bb', index % 2 === 1 && 'alt', key === activeKey && 'is-active')}
          style={{ left: `${x}%`, top: `${y}%`, width: `${size}%` }}
        >
          {size >= minLabelSize && <span>{label}</span>}
          <b>{people}</b>
        </div>
      ))}
      {!summary && <p>Nenhum departamento com pessoas ainda.</p>}
    </div>
  )
}
