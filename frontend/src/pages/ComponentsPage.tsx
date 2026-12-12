import { useState } from 'react'
import { ApiStatus } from '../components/ApiStatus'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { DataTable, type Column } from '../components/DataTable'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { Icon } from '../components/Icon'
import { LevelBadge } from '../components/LevelBadge'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { ScoreScale, type Score } from '../components/ScoreScale'
import { SegmentedFilter } from '../components/SegmentedFilter'
import { Skeleton } from '../components/Skeleton'
import { StatusBadge } from '../components/StatusBadge'
import type { FeedbackStatus } from '../lib/feedbackStatus'
import { levelLabel, levels, type Level } from '../lib/level'

const statuses: Array<{ status: FeedbackStatus; rule: string }> = [
  { status: 'ok', rule: 'prazo a mais de 30 dias.' },
  { status: 'due_soon', rule: 'prazo em até 30 dias.' },
  { status: 'overdue', rule: 'passou de 6 meses.' },
]

// Dados fictícios, só para mostrar os componentes.
type SampleRow = { id: string; name: string; role: string; level: Level; team: string; status: FeedbackStatus }

const sampleRows: SampleRow[] = [
  { id: '1', name: 'Bruno Costa', role: 'Analista de Dados', level: 'pleno', team: 'Dados', status: 'overdue' },
  { id: '2', name: 'Carla Mendes', role: 'Designer', level: 'senior', team: 'Design', status: 'due_soon' },
  { id: '3', name: 'Diego Alves', role: 'Desenvolvedor', level: 'junior', team: 'Plataforma', status: 'ok' },
]

const columns: Array<Column<SampleRow>> = [
  {
    key: 'name',
    header: 'Colaborador',
    cell: (row) => (
      <span className="name">
        <Avatar name={row.name} size="sm" />
        {row.name}
      </span>
    ),
  },
  { key: 'role', header: 'Cargo', cell: (row) => row.role, muted: true },
  { key: 'level', header: 'Nível', cell: (row) => <LevelBadge level={row.level} /> },
  { key: 'team', header: 'Time', cell: (row) => row.team, muted: true },
  { key: 'status', header: 'Próximo feedback', cell: (row) => <StatusBadge status={row.status} /> },
]

type LevelFilter = 'all' | Level

const levelOptions: Array<{ value: LevelFilter; label: string }> = [
  { value: 'all', label: 'Todos' },
  ...levels.map((level) => ({ value: level, label: levelLabel(level) })),
]

export function ComponentsPage() {
  const [filter, setFilter] = useState<LevelFilter>('all')
  const [score, setScore] = useState<Score | null>(null)
  const [deliveries, setDeliveries] = useState('')
  const [tried, setTried] = useState(false)

  const rows = filter === 'all' ? sampleRows : sampleRows.filter((row) => row.level === filter)
  const scoreError = tried && score === null ? 'Escolha uma nota de 1 a 5.' : undefined
  const deliveriesError = tried && deliveries.trim() === '' ? 'Descreva ao menos uma entrega.' : undefined
  const saved = tried && !scoreError && !deliveriesError

  return (
    <>
      <PageHeader
        eyebrow="Referência de componentes"
        title="Componentes"
        sub="A base visual das telas: status, nível, cards, tabela, formulário e os estados de carregando, vazio e erro."
      />

      <Card title="Status do feedback" aside={<span className="small muted">Cor, ícone e texto juntos. Nunca só a cor.</span>}>
        <div className="grid cols-220">
          {statuses.map(({ status, rule }) => (
            <div key={status}>
              <StatusBadge status={status} />
              <p className="small muted gap-top">
                <code>{status}</code> · {rule}
              </p>
            </div>
          ))}
        </div>
      </Card>

      <div className="grid cols-320 mt">
        <Card title="Nível, avatar e botões">
          <div className="actions">
            {levels.map((level) => (
              <LevelBadge key={level} level={level} />
            ))}
          </div>
          <div className="actions mt">
            <Avatar name="Ana Ribeiro" size="sm" label="Ana Ribeiro" />
            <Avatar name="Ana Ribeiro" label="Ana Ribeiro" />
            <Avatar name="Ana Ribeiro" size="lg" label="Ana Ribeiro" />
          </div>
          <div className="actions mt">
            <Button>Salvar</Button>
            <Button variant="ghost">Cancelar</Button>
            <Button variant="ghost" size="sm">
              <Icon name="retry" />
              Tentar novamente
            </Button>
          </div>
        </Card>

        <Card title="Conexão com a API">
          <ApiStatus />
          <p className="small muted gap-top">Consulta de saúde do servidor, sem guardar nada no navegador.</p>
        </Card>
      </div>

      <div className="filters mt">
        <SegmentedFilter label="Filtrar por nível" options={levelOptions} value={filter} onChange={setFilter} />
      </div>
      {rows.length > 0 ? (
        <DataTable caption="Colaboradores de exemplo" columns={columns} rows={rows} rowKey={(row) => row.id} />
      ) : (
        <Card label="Nenhum resultado">
          <EmptyState
            icon="search"
            title="Ninguém neste nível"
            action={
              <Button variant="ghost" size="sm" onClick={() => setFilter('all')}>
                Limpar filtro
              </Button>
            }
          >
            Nenhum colaborador de exemplo tem este nível. Escolha outro ou limpe o filtro.
          </EmptyState>
        </Card>
      )}

      <div className="grid cols-320 mt">
        <Card title="Formulário">
          <form
            className="form"
            noValidate
            onSubmit={(event) => {
              event.preventDefault()
              setTried(true)
            }}
          >
            {saved && <Note tone="ok">Exemplo validado. Nada foi enviado ao servidor.</Note>}
            <ScoreScale
              legend="Nota do ciclo"
              name="score"
              value={score}
              onChange={setScore}
              help="Nota inteira de 1 a 5."
              error={scoreError}
            />
            <Field label="Entregas do período" help="O que a pessoa entregou nos últimos 6 meses." error={deliveriesError}>
              {(control) => (
                <textarea {...control} value={deliveries} onChange={(event) => setDeliveries(event.target.value)} />
              )}
            </Field>
            <div className="actions">
              <Button type="submit">Validar exemplo</Button>
            </div>
          </form>
        </Card>

        <Card label="Carregando">
          <p className="spec">Carregando · lista de feedbacks</p>
          <div className="rows" aria-busy="true" aria-label="Carregando próximos feedbacks">
            {['60%', '50%', '66%'].map((width) => (
              <div className="row" key={width}>
                <span className="av ghost" />
                <div className="who">
                  <Skeleton width={width} />
                  <Skeleton width="38%" shape="thin" />
                </div>
                <Skeleton width="90px" shape="pill" />
              </div>
            ))}
          </div>
        </Card>

        <Card label="Vazio">
          <p className="spec">Vazio · nenhum feedback pendente</p>
          <EmptyState icon="ok" tone="ok" title="Tudo em dia">
            Nenhum feedback vence nos próximos 30 dias. Avisaremos aqui quando o próximo prazo se aproximar.
          </EmptyState>
        </Card>

        <Card label="Erro">
          <p className="spec">Erro · falha ao carregar</p>
          <div className="empty">
            <span className="ring bad">
              <Icon name="overdue" />
            </span>
            <strong>Não conseguimos carregar os dados</strong>
            <p>A conexão com o servidor falhou. Seus registros estão salvos. Tente de novo em instantes.</p>
            <Button variant="ghost" size="sm">
              <Icon name="retry" />
              Tentar novamente
            </Button>
          </div>
        </Card>
      </div>
    </>
  )
}
