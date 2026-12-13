import { useState } from 'react'
import { Link } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { LoadState } from '../components/LoadState'
import { PageHeader } from '../components/PageHeader'
import { StatusBadge } from '../components/StatusBadge'
import { buttonClass } from '../lib/classes'
import { dueText, filterEmployees, positionLabel, type EmployeeSummary } from '../lib/employees'
import { paths } from '../lib/paths'
import { useApi } from '../lib/useApi'

/** Novo feedback: escolha de quem será avaliado. O backend diz quem pode ser. */
export function EscolherPessoaPage() {
  const { data, error, reload } = useApi<EmployeeSummary[]>('/employees')
  const people = data?.filter((person) => person.canReview)
  return (
    <>
      <PageHeader
        eyebrow="Novo feedback"
        title="Quem você vai avaliar?"
        sub="Só aparece quem você pode avaliar agora, com o prazo mais urgente primeiro."
      />
      {!people ? (
        <LoadState what="as pessoas" error={error} onRetry={reload} />
      ) : people.length > 0 ? (
        <PeopleList people={people} />
      ) : (
        <Card label="Ninguém para avaliar">
          <EmptyState
            icon="info"
            title="Ninguém para avaliar agora"
            action={
              <Link className={buttonClass('ghost', 'sm')} to={paths.colaboradores}>
                Ver colaboradores
              </Link>
            }
          >
            Líderes avaliam o próprio time. Administradores avaliam quem não tem líder. Cada pessoa recebe no máximo um
            feedback por dia.
          </EmptyState>
        </Card>
      )}
    </>
  )
}

function PeopleList({ people }: { people: EmployeeSummary[] }) {
  const [query, setQuery] = useState('')
  const found = filterEmployees(people, { query, level: 'all', isActive: true })
  return (
    <>
      <div className="filters">
        <Field label="Buscar">
          {(control) => (
            <input
              {...control}
              type="search"
              placeholder="Nome, cargo ou área de estudo"
              autoComplete="off"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
            />
          )}
        </Field>
      </div>
      <Card label="Pessoas que você pode avaliar">
        {found.length > 0 ? (
          <div className="rows">
            {found.map((person) => (
              <div className="row" key={person.id}>
                <Avatar name={person.name} />
                <div className="who">
                  <Link to={paths.feedback(person.id)}>{person.name}</Link>
                  <span>{[positionLabel(person), person.team ?? 'Sem time'].join(' · ')}</span>
                </div>
                <StatusBadge status={person.nextFeedback.status} />
                <span className="when">{dueText(person.nextFeedback.daysUntilDue)}</span>
              </div>
            ))}
          </div>
        ) : (
          <EmptyState icon="search" title="Ninguém encontrado">
            Nenhuma pessoa que você pode avaliar corresponde à busca.
          </EmptyState>
        )}
      </Card>
    </>
  )
}
