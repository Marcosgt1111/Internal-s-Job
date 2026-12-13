import { useRef, useState } from 'react'
import { Link } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { DataTable, type Column } from '../components/DataTable'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { LevelBadge } from '../components/LevelBadge'
import { LoadState } from '../components/LoadState'
import { PageHeader } from '../components/PageHeader'
import { SegmentedFilter } from '../components/SegmentedFilter'
import { StatusBadge } from '../components/StatusBadge'
import { buttonClass } from '../lib/classes'
import {
  dueText,
  filterEmployees,
  formatScore,
  peopleCount,
  shortDate,
  shortMonth,
  type EmployeeSummary,
} from '../lib/employees'
import { levelLabel, levels, type Level } from '../lib/level'
import { paths } from '../lib/paths'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'

type LevelFilter = Level | 'all'
type Situation = 'active' | 'inactive'

const levelOptions: { value: LevelFilter; label: string }[] = [
  { value: 'all', label: 'Todos' },
  ...levels.map((level) => ({ value: level, label: levelLabel(level) })),
]

const situationOptions: { value: Situation; label: string }[] = [
  { value: 'active', label: 'Ativas' },
  { value: 'inactive', label: 'Desativadas' },
]

const columns: Column<EmployeeSummary>[] = [
  {
    key: 'name',
    header: 'Nome',
    cell: (person) => (
      <span className="name">
        <Avatar name={person.name} size="sm" />
        <Link to={paths.perfil(person.id)}>{person.name}</Link>
      </span>
    ),
  },
  { key: 'title', header: 'Cargo', muted: true, cell: (person) => person.title },
  { key: 'level', header: 'Nível', cell: (person) => <LevelBadge level={person.level} /> },
  { key: 'team', header: 'Time', muted: true, cell: (person) => person.team ?? 'Sem time' },
  { key: 'hired', header: 'Admissão', muted: true, cell: (person) => shortMonth(person.hireDate) },
  {
    key: 'score',
    header: 'Nota',
    cell: ({ averageScore }) =>
      averageScore === null ? <span className="muted">Sem nota</span> : formatScore(averageScore),
  },
  {
    key: 'next',
    header: 'Próximo feedback',
    cell: ({ isActive, nextFeedback }) =>
      isActive ? (
        <span className="next">
          <StatusBadge status={nextFeedback.status} />
          <small>
            {dueText(nextFeedback.daysUntilDue)} · {shortDate(nextFeedback.dueDate)}
          </small>
        </span>
      ) : (
        <span className="muted">Conta desativada</span>
      ),
  },
]

/** Colaboradores: administradores veem todos; líderes recebem do backend só os próprios times. */
export function ColaboradoresPage() {
  const isAdmin = useSession().role === 'admin'
  const { data: people, error, reload } = useApi<EmployeeSummary[]>('/employees')
  const [query, setQuery] = useState('')
  const [level, setLevel] = useState<LevelFilter>('all')
  const [situation, setSituation] = useState<Situation>('active')
  const search = useRef<HTMLInputElement>(null)

  const found = people && filterEmployees(people, { query, level, isActive: situation === 'active' })
  const activeCount = people?.filter((person) => person.isActive).length ?? 0

  function clearFilters() {
    setQuery('')
    setLevel('all')
    search.current?.focus()
  }

  return (
    <>
      <PageHeader
        eyebrow={people ? `${peopleCount(activeCount)} com conta ativa${isAdmin ? '' : ' no seu time'}` : 'Pessoas'}
        title="Colaboradores"
        actions={
          isAdmin && (
            <Link className={buttonClass()} to={paths.novoColaborador}>
              Novo colaborador
            </Link>
          )
        }
      />
      {!found ? (
        <LoadState what="os colaboradores" error={error} onRetry={reload} />
      ) : (
        <>
          <div className="filters">
            <Field label="Buscar">
              {(control) => (
                <input
                  {...control}
                  ref={search}
                  type="search"
                  placeholder="Nome, cargo ou área de estudo"
                  autoComplete="off"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                />
              )}
            </Field>
            <SegmentedFilter label="Filtrar por nível" options={levelOptions} value={level} onChange={setLevel} />
            {isAdmin && (
              <SegmentedFilter
                label="Filtrar por situação da conta"
                options={situationOptions}
                value={situation}
                onChange={setSituation}
              />
            )}
          </div>
          {found.length > 0 ? (
            <DataTable caption="Colaboradores" columns={columns} rows={found} rowKey={(row) => String(row.id)} />
          ) : (
            <Card label="Nenhum resultado">
              <EmptyState
                icon="search"
                title="Ninguém encontrado"
                action={
                  <Button variant="ghost" size="sm" onClick={clearFilters}>
                    Limpar filtros
                  </Button>
                }
              >
                Nenhuma pessoa corresponde à busca e aos filtros escolhidos. Tente outro nome, cargo ou área de estudo.
              </EmptyState>
            </Card>
          )}
          <p className="small muted list-count" role="status">
            Mostrando {peopleCount(found.length)}
          </p>
        </>
      )}
    </>
  )
}
