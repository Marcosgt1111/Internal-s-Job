import { Link } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { Icon } from '../components/Icon'
import { LevelChart } from '../components/LevelChart'
import { LoadState } from '../components/LoadState'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'
import { buttonClass, cx } from '../lib/classes'
import {
  readyRuleText,
  scopeText,
  summaryText,
  type Dashboard,
  type ReadyPerson,
  type UpcomingPerson,
} from '../lib/dashboard'
import { dueText, formatScore, longDate, positionLabel } from '../lib/employees'
import { statusView, type FeedbackStatus } from '../lib/feedbackStatus'
import { levelLabel } from '../lib/level'
import { paths } from '../lib/paths'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'

/** Painel: administradores veem todas as pessoas; líderes recebem do backend só os próprios times. */
export function PainelPage() {
  const { data, error, reload } = useApi<Dashboard>('/dashboard')
  return (
    <>
      <PageHeader
        eyebrow={data ? longDate(data.today) : 'Visão geral'}
        title="Painel"
        sub={data && data.totals.active > 0 ? summaryText(data.totals) : undefined}
        actions={
          <Link className={buttonClass('ghost')} to={paths.colaboradores}>
            Ver todos os colaboradores
          </Link>
        }
      />
      {data ? <Overview data={data} /> : <LoadState what="o painel" error={error} onRetry={reload} />}
    </>
  )
}

function Overview({ data }: { data: Dashboard }) {
  const isAdmin = useSession().role === 'admin'
  const { totals, upcoming } = data
  const nobody = totals.active === 0 && <NobodyYet isAdmin={isAdmin} />

  return (
    <>
      <div className="grid kpis">
        <Total status="overdue" label="Atrasados" value={totals.overdue} hint="Passaram do prazo de 6 meses" />
        <Total status="due_soon" label="Vencem em 30 dias" value={totals.dueSoon} hint="Já dá para agendar a conversa" />
        <Total status="ok" label="Em dia" value={totals.ok} hint="Próximo prazo daqui a mais de 30 dias" />
        <Total label="Pessoas ativas" value={totals.active} hint={scopeText(data, isAdmin)} />
      </div>

      <div className="split">
        <Card
          className="main"
          title="Próximos feedbacks"
          aside={upcoming.length > 0 && <Link to={paths.colaboradores}>Ver todos</Link>}
        >
          {nobody || <UpcomingList people={upcoming} />}
        </Card>
        <Card className="side" title="Quem forma o time" aside={<span className="small muted">por nível</span>}>
          {nobody || <LevelChart counts={data.levels} />}
        </Card>
      </div>

      <section className="ready" aria-labelledby="prontos">
        <div className="card-h">
          <h2 id="prontos">Prontos para subir</h2>
          {data.ready.length > 0 && <span className="small muted">{readyRuleText(data.readyRule)}</span>}
        </div>
        {data.ready.length > 0 ? (
          <div className="grid cols-260">
            {data.ready.map((person) => (
              <ReadyCard key={person.id} person={person} />
            ))}
          </div>
        ) : (
          <div className="card">
            {nobody || (
              <EmptyState icon="info" title="Ninguém atende ao critério agora">
                {readyRuleText(data.readyRule)}.
              </EmptyState>
            )}
          </div>
        )}
      </section>
    </>
  )
}

function NobodyYet({ isAdmin }: { isAdmin: boolean }) {
  return (
    <EmptyState icon="info" title={isAdmin ? 'Ninguém com conta ativa' : 'Seu time ainda não tem ninguém ativo'}>
      {isAdmin
        ? 'As pessoas aparecem aqui depois de cadastradas em Colaboradores.'
        : 'As pessoas aparecem aqui quando a administração as incluir no seu time.'}
    </EmptyState>
  )
}

type TotalProps = { label: string; value: number; hint: string; status?: FeedbackStatus }

function Total({ label, value, hint, status }: TotalProps) {
  const view = status && statusView(status)
  return (
    <div className={cx('card kpi', status === 'overdue' && value > 0 && 'is-overdue')}>
      <span className="lbl">
        {view && <Icon name={view.icon} className={`ico ${view.className}`} />}
        {label}
      </span>
      <span className="num">{value}</span>
      <span className="hint">{hint}</span>
    </div>
  )
}

function UpcomingList({ people }: { people: UpcomingPerson[] }) {
  if (people.length === 0) {
    return (
      <EmptyState icon="ok" tone="ok" title="Tudo em dia">
        Nenhum feedback atrasado nem vencendo nos próximos 30 dias.
      </EmptyState>
    )
  }
  return (
    <div className="rows">
      {people.map((person) => (
        <div className="row" key={person.id}>
          <Avatar name={person.name} />
          <div className="who">
            <Link to={paths.perfil(person.id)}>{person.name}</Link>
            <span>
              {positionLabel(person)} · {person.team ?? 'Sem time'}
            </span>
          </div>
          <StatusBadge status={person.nextFeedback.status} />
          <span className="when">{dueText(person.nextFeedback.daysUntilDue)}</span>
          <span className="do">
            {person.canReview ? (
              <Link
                className={buttonClass('ghost', 'sm')}
                to={paths.feedback(person.id)}
                aria-label={`Registrar feedback de ${person.name}`}
              >
                Registrar
              </Link>
            ) : (
              person.leader && <span className="small muted">Com {person.leader}</span>
            )}
          </span>
        </div>
      ))}
    </div>
  )
}

function ReadyCard({ person }: { person: ReadyPerson }) {
  const average = formatScore(person.averageScore)
  return (
    <div className="card promo">
      <span className="eyebrow">{person.team ?? 'Sem time'}</span>
      <span className="nm">{person.name}</span>
      <div className="meta">
        <span>
          {levelLabel(person.level)} para {levelLabel(person.nextLevel)}
        </span>
        <span className="money mid" role="img" aria-label={`Média ${average}`}>
          {average}
        </span>
      </div>
      <div className="actions">
        {person.canPromote && (
          <Link
            className={buttonClass('solid', 'sm')}
            to={paths.promocao(person.id)}
            aria-label={`Avaliar promoção de ${person.name}`}
          >
            Avaliar promoção
          </Link>
        )}
        <Link
          className={buttonClass('ghost', 'sm')}
          to={paths.perfil(person.id)}
          aria-label={`Ver perfil de ${person.name}`}
        >
          Ver perfil
        </Link>
      </div>
    </div>
  )
}
