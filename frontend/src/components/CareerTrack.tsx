import { cx } from '../lib/classes'
import { positionLabel } from '../lib/employees'
import { levelLabel } from '../lib/level'
import { periodText, previousPositions, trackOf, type MySpace } from '../lib/me'

/** Os quatro níveis do cargo atual e, abaixo, os cargos anteriores. */
export function CareerTrack({ person }: { person: Pick<MySpace, 'title' | 'level' | 'career'> }) {
  return (
    <>
      <ol className="track">
        {trackOf(person).map(({ level, state, text }, index) => (
          <li key={level} className={cx('step', state)} aria-current={state === 'now' ? 'step' : undefined}>
            <span className="n">
              Nível {index + 1}
              {state === 'now' && ' · atual'}
            </span>
            <b>{levelLabel(level)}</b>
            {text && <small>{text}</small>}
          </li>
        ))}
      </ol>
      {previousPositions(person).map((step) => (
        <p className="small muted before" key={`${step.since} ${positionLabel(step)}`}>
          Antes: {positionLabel(step)} ({periodText(step)})
        </p>
      ))}
    </>
  )
}
