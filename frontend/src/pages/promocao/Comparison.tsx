import { Icon } from '../../components/Icon'
import { formatMoney, positionLabel, shortMonth } from '../../lib/employees'
import { levelLabel } from '../../lib/level'
import {
  differenceSentence,
  differenceText,
  durationText,
  type PromotionEvaluation,
  type PromotionPosition,
} from '../../lib/promotion'

type ComparisonProps = {
  current: PromotionEvaluation['current']
  proposed: PromotionPosition | undefined
  today: string
}

/**
 * Cargo atual e proposto lado a lado; no celular, um embaixo do outro, o atual primeiro. A
 * diferença é anunciada por leitores de tela quando o cargo proposto muda.
 */
export function Comparison({ current, proposed, today }: ComparisonProps) {
  return (
    <div className="compare">
      <section className="compare-side" aria-labelledby="compare-current">
        <p className="eyebrow" id="compare-current">
          Atual · {levelLabel(current.level)}
        </p>
        <p className="compare-role">{positionLabel(current)}</p>
        <p className="small muted">
          Desde {shortMonth(current.since)} ({durationText(current.since, today)})
        </p>
        <p className="compare-money">{formatMoney(current.baseSalaryCents)}</p>
      </section>
      <span className="compare-arrow" aria-hidden="true">
        <Icon name="arrow" />
      </span>
      <section className="compare-side proposed" aria-labelledby="compare-proposed">
        <p className="eyebrow" id="compare-proposed">
          Proposto{proposed && ` · ${levelLabel(proposed.level)}`}
        </p>
        {proposed ? (
          <>
            <p className="compare-role">{positionLabel(proposed)}</p>
            <p className="compare-money">{formatMoney(proposed.baseSalaryCents)}</p>
            <span className="compare-delta" aria-hidden="true">
              {differenceText(current.baseSalaryCents, proposed.baseSalaryCents)}
            </span>
          </>
        ) : (
          <p className="compare-role muted">Escolha o cargo proposto</p>
        )}
        <p className="sr-only" aria-live="polite">
          {proposed &&
            `Proposto: ${positionLabel(proposed)}, ${formatMoney(proposed.baseSalaryCents)}. ${differenceSentence(current.baseSalaryCents, proposed.baseSalaryCents)}`}
        </p>
      </section>
    </div>
  )
}
