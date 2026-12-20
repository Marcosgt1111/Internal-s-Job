import { useState } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { ActivationButton } from '../components/ActivationButton'
import { Avatar } from '../components/Avatar'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { LoadState } from '../components/LoadState'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { ReviewText } from '../components/ReviewText'
import { ScoreBars } from '../components/ScoreBars'
import { StatusBadge } from '../components/StatusBadge'
import { buttonClass } from '../lib/classes'
import {
  dueText,
  formatMoney,
  longDate,
  type CareerStep,
  pendingText,
  positionLabel,
  shortDate,
  type Profile,
  type ProfileNotice,
  type Review,
} from '../lib/employees'
import { levelLabel } from '../lib/level'
import { periodText } from '../lib/me'
import { paths } from '../lib/paths'
import { localDate } from '../lib/promotion'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'
import { CancelPromotionDialog } from './promocao/CancelPromotionDialog'

/** Perfil: dados e histórico. O backend decide quem pode abrir e o que vem. */
export function PerfilPage() {
  const { id = '' } = useParams()
  const { data: person, error, reload } = useApi<Profile>(`/employees/${encodeURIComponent(id)}`)

  if (person) return <ProfileView person={person} onChanged={reload} />
  return (
    <>
      <PageHeader eyebrow="Colaborador" title="Perfil" />
      {error?.status === 404 ? (
        <Card label="Pessoa não encontrada">
          <EmptyState
            icon="search"
            title="Pessoa não encontrada"
            action={
              <Link className={buttonClass('ghost', 'sm')} to={paths.colaboradores}>
                Ver colaboradores
              </Link>
            }
          >
            O endereço pode estar errado ou esta pessoa não faz parte do seu time.
          </EmptyState>
        </Card>
      ) : (
        <LoadState what="o perfil" error={error} onRetry={reload} />
      )}
    </>
  )
}

function ProfileView({ person, onChanged }: { person: Profile; onChanged: () => void }) {
  const session = useSession()
  const notice = useLocation().state as ProfileNotice | null
  const { admin } = person
  const canReview = person.newReviewWindow !== null
  const latest = person.reviews.at(0)
  const teamsLed = admin?.leadsTeams.map((team) => team.name) ?? []

  return (
    <>
      <PageHeader
        avatar={<Avatar name={person.name} size="lg" />}
        eyebrow={[levelLabel(person.level), person.team ?? 'Sem time', person.department].filter(Boolean).join(' · ')}
        title={person.name}
        actions={
          (admin || canReview) && (
            <div className="actions">
              {admin?.canPromote && (
                <Link className={buttonClass('ghost')} to={paths.promocao(person.id)}>
                  Avaliar promoção
                </Link>
              )}
              {admin && session.employeeId !== person.id && (
                <ActivationButton
                  userId={admin.userId}
                  name={person.name}
                  isActive={person.isActive}
                  leadsTeams={teamsLed}
                  onChanged={onChanged}
                />
              )}
              {admin && (
                <Link
                  className={buttonClass(canReview ? 'ghost' : 'solid')}
                  to={paths.editarColaborador(person.id)}
                >
                  Editar
                </Link>
              )}
              {canReview && (
                <Link className={buttonClass()} to={paths.feedback(person.id)}>
                  Registrar feedback
                </Link>
              )}
            </div>
          )
        }
      />
      {!person.isActive && <Note>Esta conta está desativada: a pessoa não entra no sistema.</Note>}
      {person.isActive && notice === 'updated' && <Note tone="ok">Alterações salvas.</Note>}
      {person.isActive && notice === 'created' && !admin?.hasPassword && (
        <Note tone="ok">
          Cadastro criado. Para a pessoa entrar, gere o convite na tela <Link to={paths.acessos}>Acessos</Link>.
        </Note>
      )}

      <div className="split">
        <Card className="main" label="Dados da pessoa">
          <dl className="facts">
            <Fact label="Cargo" value={positionLabel(person)} />
            {/* Sem líder acima, quem dá o feedback é a administração. */}
            <Fact label="Liderança" value={person.leader ?? 'Administração'} />
            <Fact label="Admissão" value={longDate(person.hireDate)} />
            <Fact label="Área de estudo" value={person.studyArea} />
            <Fact label="Especialização" value={person.specialization} />
            <Fact label="Time" value={person.team ?? 'Sem time'} />
            {admin && <Fact label="E-mail" value={admin.email} />}
            {teamsLed.length > 0 && <Fact label="Lidera" value={teamsLed.join(', ')} />}
          </dl>
        </Card>
        {person.isActive && <NextFeedbackCard person={person} />}
      </div>

      {person.pendingReviews.map((pending) => (
        <div className="mt" key={pending.date}>
          <Note>
            Conversa de {shortDate(pending.date)} · {pendingText(pending)}
          </Note>
        </div>
      ))}

      {latest ? (
        <div className="split mt">
          <Card className="side" title="Desempenho por ciclo" aside={<span className="small muted">escala de 1 a 5</span>}>
            <ScoreBars reviews={person.reviews} />
          </Card>
          <FeedbackCard personId={person.id} latest={latest} older={person.reviews.slice(1)} />
        </div>
      ) : (
        person.pendingReviews.length === 0 && (
          <Card className="mt" title="Feedbacks">
            <EmptyState icon="info" title="Nenhum feedback ainda">
              O primeiro aparece aqui depois de registrado.
            </EmptyState>
          </Card>
        )
      )}

      <div className="split mt">
        <CareerCard name={person.name} career={person.career} onChanged={onChanged} />
        {admin && (
          <Card className="side" title="Remuneração base">
            <div className="money">{formatMoney(admin.baseSalaryCents)}</div>
            <p className="small muted gap-top">Visível só para administradores.</p>
          </Card>
        )}
      </div>
    </>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value || <span className="muted">Não informada</span>}</dd>
    </div>
  )
}

function NextFeedbackCard({ person }: { person: Profile }) {
  const { status, daysUntilDue, dueDate } = person.nextFeedback
  // O prazo conta também a conversa que a própria pessoa ainda não pode ler.
  const lastDate = [...person.reviews, ...person.pendingReviews].map((review) => review.date).sort().at(-1)
  const start = lastDate
    ? `do último feedback, de ${longDate(lastDate)}`
    : `da admissão, em ${longDate(person.hireDate)}`
  return (
    <Card className="side" title="Próximo feedback" aside={<StatusBadge status={status} />}>
      <div className="money big">{dueText(daysUntilDue)}</div>
      <p className="small muted gap-top">
        Prazo em {longDate(dueDate)}. Conta 6 meses a partir {start}.
      </p>
      {person.newReviewWindow && (
        <div className="actions mt">
          <Link className={buttonClass('solid', 'sm')} to={paths.feedback(person.id)}>
            Registrar agora
          </Link>
        </div>
      )}
    </Card>
  )
}

type FeedbackCardProps = { personId: number; latest: Review; older: ReadonlyArray<Review> }

function FeedbackCard({ personId, latest, older }: FeedbackCardProps) {
  return (
    <Card
      className="main"
      title="Último feedback"
      aside={
        <span className="small muted">
          Por {latest.reviewer}, em {longDate(latest.date)}
        </span>
      }
    >
      <ReviewText review={latest} />
      {latest.editWindow && (
        <div className="correct">
          <Link className={buttonClass('ghost', 'sm')} to={paths.corrigirFeedback(personId, latest.id)}>
            Corrigir
          </Link>
          <span className="small muted">Disponível só para você, até 24 horas depois do registro.</span>
        </div>
      )}
      {older.length > 0 && (
        <div className="older">
          <h3>Feedbacks anteriores</h3>
          {older.map((review) => (
            <details key={review.id}>
              <summary>
                <span>{longDate(review.date)}</span>
                <span className="muted small">Por {review.reviewer}</span>
                <span>Nota {review.score}</span>
              </summary>
              <ReviewText review={review} />
            </details>
          ))}
        </div>
      )}
    </Card>
  )
}

function CareerCard({ name, career, onChanged }: { name: string; career: CareerStep[]; onChanged: () => void }) {
  const [cancelling, setCancelling] = useState<number>()
  const [cancelled, setCancelled] = useState(false)
  const index = career.findIndex((step) => step.promotion?.promotionId === cancelling)
  const step = career[index]
  return (
    <Card className="main" title="Trajetória">
      {cancelled && <Note tone="ok">Promoção anulada. O cargo anterior voltou a valer.</Note>}
      <div className="rows">
        {career.map((item) => (
          <div className="row" key={`${item.since} ${positionLabel(item)}`}>
            <div className="who">
              <strong>{positionLabel(item)}</strong>
              {item.justification && <span>Promoção com a justificativa “{item.justification}”</span>}
              {item.promotion && <PromotionFacts record={item.promotion} />}
              {item.promotion?.cancelUntil && (
                <span>
                  <button type="button" className="link" onClick={() => setCancelling(item.promotion?.promotionId)}>
                    Anular promoção
                  </button>{' '}
                  até {localDate(item.promotion.cancelUntil)}
                </span>
              )}
            </div>
            <span className="when">{periodText(item)}</span>
          </div>
        ))}
      </div>
      {step?.promotion && (
        <CancelPromotionDialog
          name={name}
          promotionId={step.promotion.promotionId}
          step={step}
          previous={career[index + 1]}
          onCancelled={() => {
            setCancelling(undefined)
            setCancelled(true)
            onChanged()
          }}
          onClose={() => setCancelling(undefined)}
        />
      )}
    </Card>
  )
}

/** Quem registrou e as remunerações da época. Só administradores recebem. */
function PromotionFacts({ record }: { record: NonNullable<CareerStep['promotion']> }) {
  if (!record.promotedBy || record.oldSalaryCents === null || record.newSalaryCents === null) {
    return <span>Registrada antes de o sistema guardar quem promoveu e as remunerações.</span>
  }
  return (
    <span>
      Registrada por {record.promotedBy} em {localDate(record.registeredAt)} ·{' '}
      {formatMoney(record.oldSalaryCents)} para {formatMoney(record.newSalaryCents)}
    </span>
  )
}
