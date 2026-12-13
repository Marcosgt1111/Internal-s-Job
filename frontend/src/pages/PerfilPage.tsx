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
  positionLabel,
  shortMonth,
  type Profile,
  type ProfileNotice,
  type Review,
} from '../lib/employees'
import { levelLabel } from '../lib/level'
import { paths } from '../lib/paths'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'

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
        {person.isActive && <NextFeedbackCard person={person} lastReview={latest} />}
      </div>

      {latest ? (
        <div className="split mt">
          <Card className="side" title="Desempenho por ciclo" aside={<span className="small muted">escala de 1 a 5</span>}>
            <ScoreBars reviews={person.reviews} />
          </Card>
          <FeedbackCard personId={person.id} latest={latest} older={person.reviews.slice(1)} />
        </div>
      ) : (
        <Card className="mt" title="Feedbacks">
          <EmptyState icon="info" title="Nenhum feedback ainda">
            O primeiro aparece aqui depois de registrado.
          </EmptyState>
        </Card>
      )}

      <div className="split mt">
        <CareerCard career={person.career} />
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

function NextFeedbackCard({ person, lastReview }: { person: Profile; lastReview: Review | undefined }) {
  const { status, daysUntilDue, dueDate } = person.nextFeedback
  const start = lastReview
    ? `do último feedback, de ${longDate(lastReview.date)}`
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

function CareerCard({ career }: { career: Profile['career'] }) {
  return (
    <Card className="main" title="Trajetória">
      <div className="rows">
        {career.map((step) => (
          <div className="row" key={`${step.since} ${positionLabel(step)}`}>
            <div className="who">
              <strong>{positionLabel(step)}</strong>
              {step.justification && <span>Promoção com a justificativa “{step.justification}”</span>}
            </div>
            <span className="when">
              {step.until ? `${shortMonth(step.since)} a ${shortMonth(step.until)}` : `Desde ${shortMonth(step.since)}`}
            </span>
          </div>
        ))}
      </div>
    </Card>
  )
}
