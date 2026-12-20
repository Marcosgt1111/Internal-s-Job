import { Card } from '../../components/Card'
import { StatusBadge } from '../../components/StatusBadge'
import { formatScore, shortMonth } from '../../lib/employees'
import { plural } from '../../lib/text'
import { averageText, lateText, missingTexts, trendView, type PromotionEvaluation } from '../../lib/promotion'

type EvidenceProps = { evaluation: PromotionEvaluation }

/** Nota, tendência e prazos. Tudo conta só no nível atual, como "Prontos para subir". */
export function Evidence({ evaluation }: EvidenceProps) {
  const { evidence, current } = evaluation
  const trend = trendView(evidence.trend)
  const missing = missingTexts(evidence.missing, evidence.readyRule, evidence.reviewCount)
  const rule = evidence.readyRule
  return (
    <Card className="side" title="Evidências">
      <div className="rows">
        <div className="row">
          <div className="who">
            <strong>Nota média</strong>
            <span>
              {plural(evidence.reviewCount, 'feedback', 'feedbacks')} no nível, desde {shortMonth(current.levelSince)}
            </span>
          </div>
          <span className="money mid">{averageText(evidence.averageScore)}</span>
        </div>
        <div className="row">
          <div className="who">
            <strong>Tendência</strong>
            <span>{trend.detail}</span>
          </div>
          <span className="trend">{trend.label}</span>
        </div>
        <div className="row">
          <div className="who">
            <strong>Feedbacks em dia</strong>
            <span>{lateText(evidence.lateGaps, evidence.recordedReviews)}</span>
          </div>
          <StatusBadge status={evidence.nextFeedback.status} />
        </div>
      </div>
      <div className="criteria">
        <h3>Prontos para subir</h3>
        {missing.length === 0 ? (
          <p className="small">Cumpre o critério do Painel.</p>
        ) : (
          <>
            <p className="small muted">
              Não cumpre o critério do Painel (média de {formatScore(rule.minAverage)}, {rule.minReviews} feedbacks e{' '}
              {rule.minMonths} meses no nível). A promoção ainda pode ser registrada.
            </p>
            <ul className="small">
              {missing.map((text) => (
                <li key={text}>{text}</li>
              ))}
            </ul>
          </>
        )}
      </div>
      <p className="small muted gap-top">Remuneração visível só para administradores.</p>
    </Card>
  )
}
