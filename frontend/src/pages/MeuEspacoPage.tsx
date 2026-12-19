import { CareerTrack } from '../components/CareerTrack'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { LoadState } from '../components/LoadState'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { ReviewText } from '../components/ReviewText'
import { StatusBadge } from '../components/StatusBadge'
import { dueText, formatMoney, longDate, pendingText, positionLabel, shortDate } from '../lib/employees'
import { agreementText, firstName, type MySpace } from '../lib/me'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'

/** Meu espaço: só os dados de quem está logado. O backend usa a sessão, e não um id. */
export function MeuEspacoPage() {
  const session = useSession()
  const { data, error, reload } = useApi<MySpace>('/me')
  return (
    <>
      <PageHeader
        eyebrow="Visão do colaborador"
        title={`Olá, ${firstName(session.name)}`}
        sub="Aqui ficam seus feedbacks, sua trajetória e o que vem a seguir."
      />
      {data ? <Space person={data} /> : <LoadState what="o seu espaço" error={error} onRetry={reload} />}
    </>
  )
}

function Space({ person }: { person: MySpace }) {
  return (
    <>
      <div className="split">
        <NextTalkCard person={person} />
        <Card className="side" title="Sua remuneração base">
          <div className="money">{formatMoney(person.baseSalaryCents)}</div>
          <p className="small muted gap-top">
            {positionLabel(person)}. Só você e administradores veem este valor.
          </p>
        </Card>
      </div>
      <Card className="mt" title="Sua trilha" aside={<span className="small muted">{person.title}</span>}>
        <CareerTrack person={person} />
      </Card>
      <HistoryCard person={person} />
    </>
  )
}

function NextTalkCard({ person }: { person: MySpace }) {
  const { status, daysUntilDue, dueDate } = person.nextFeedback
  const isFirst = person.reviews.length === 0 && person.pendingReviews.length === 0
  const agreement = agreementText(person)
  return (
    <Card
      className="main"
      title={isFirst ? 'Sua primeira conversa' : 'Sua próxima conversa'}
      aside={<StatusBadge status={status} />}
    >
      <div className="money big">{dueText(daysUntilDue)}</div>
      <p className="muted talk">
        {daysUntilDue < 0 ? 'O prazo era' : 'Até'} {longDate(dueDate)}, com {person.leader ?? 'a Administração'}. Vale
        levar suas entregas do ciclo e o que quer desenvolver.
      </p>
      <Note>
        {agreement.label}
        {agreement.text && <strong className="agreement">{agreement.text}</strong>}
      </Note>
    </Card>
  )
}

function HistoryCard({ person: { reviews, pendingReviews } }: { person: MySpace }) {
  const total = reviews.length + pendingReviews.length
  if (total === 0) {
    return (
      <Card className="mt" title="Seus feedbacks">
        <EmptyState icon="info" title="Nenhum feedback ainda">
          O primeiro aparece aqui 24 horas depois de registrado.
        </EmptyState>
      </Card>
    )
  }
  return (
    <Card
      className="mt"
      title="Seus feedbacks"
      aside={<span className="small muted">{total === 1 ? '1 conversa' : `${total} conversas`}</span>}
    >
      <div className="older history">
        {pendingReviews.map((pending) => (
          <p className="pending" key={pending.date}>
            Conversa de {shortDate(pending.date)} <span className="muted small">· {pendingText(pending)}</span>
          </p>
        ))}
        {reviews.map((review) => (
          <details key={review.id}>
            <summary>
              <span>Conversa de {shortDate(review.date)}</span>
              <span className="muted small">Com {review.reviewer}</span>
              <span>Nota {review.score}</span>
            </summary>
            <ReviewText review={review} />
          </details>
        ))}
      </div>
    </Card>
  )
}
