import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'
import { BubbleMap } from '../components/BubbleMap'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { LoadState } from '../components/LoadState'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { PositionTrack } from '../components/PositionTrack'
import { peopleCount } from '../lib/employees'
import { choosePosition, summaryText, type Department, type Organization, type Position, type Team } from '../lib/organization'
import { paths } from '../lib/paths'
import { useSession } from '../lib/session'
import { plural } from '../lib/text'
import { useApi } from '../lib/useApi'
import { OrganizationDialogs, type OpenDialog } from './organizacao/OrganizationDialogs'

/** O aviso de salvo fica sobre a tela: o cadastro pode ter sido feito lá embaixo. */
const noticeMs = 6000

/** Organização: administradores cuidam dos cadastros; líderes veem a estrutura e as quantidades. */
export function OrganizacaoPage() {
  const isAdmin = useSession().role === 'admin'
  const { data, error, reload } = useApi<Organization>('/organization')
  const [dialog, setDialog] = useState<OpenDialog>()
  const [notice, setNotice] = useState('')
  const [title, setTitle] = useState('')
  const heading = useRef<HTMLHeadingElement>(null)
  const hasSaved = useRef(false)
  const onOpen = isAdmin ? open : undefined

  useEffect(() => {
    if (!notice) return
    const timer = setTimeout(() => setNotice(''), noticeMs)
    return () => clearTimeout(timer)
  }, [notice])

  // O botão que abriu a janela pode sumir com os dados novos (exclusão, por exemplo).
  // Sem isto, quem usa teclado ou leitor de tela perderia o lugar.
  useEffect(() => {
    if (!hasSaved.current) return
    hasSaved.current = false
    if (document.activeElement === document.body) heading.current?.focus({ preventScroll: true })
  }, [data])

  function open(next: OpenDialog) {
    setNotice('')
    setDialog(next)
  }

  function saved(text: string) {
    setDialog(undefined)
    setNotice(text)
    hasSaved.current = true
    reload()
  }

  return (
    <>
      <PageHeader
        eyebrow={data ? summaryText(data) : 'Estrutura'}
        title="Organização"
        titleRef={heading}
        actions={onOpen && data && <Button onClick={() => onOpen({ kind: 'department' })}>Novo departamento</Button>}
      />
      {data && error && <Note tone="bad">A tela pode estar desatualizada. {error.message}</Note>}
      {data ? (
        <>
          <Structure data={data} onOpen={onOpen} />
          <Career positions={data.positions} title={title} onSelect={setTitle} onOpen={onOpen} />
        </>
      ) : (
        <LoadState what="a organização" error={error} onRetry={reload} />
      )}
      {data && dialog && (
        <OrganizationDialogs
          data={data}
          dialog={dialog}
          onOpen={open}
          onSaved={saved}
          onPositionCreated={setTitle}
          onReload={reload}
          onClose={() => setDialog(undefined)}
        />
      )}
      {notice && (
        <div className="toast">
          <Note tone="ok">{notice}</Note>
        </div>
      )}
    </>
  )
}

/** Ausente para líderes: sem ela, a tela é só de leitura. */
type OnOpen = ((dialog: OpenDialog) => void) | undefined

function Structure({ data, onOpen }: { data: Organization; onOpen: OnOpen }) {
  const { departments, peopleWithoutTeam } = data
  const list = useRef<HTMLUListElement>(null)
  const [activeId, setActiveId] = useState<number>()

  // O departamento que cruza o meio da tela acende o círculo dele.
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries.find(({ isIntersecting }) => isIntersecting)
        if (entry) setActiveId(Number((entry.target as HTMLElement).dataset.id))
      },
      { rootMargin: '-45% 0px -45% 0px' },
    )
    list.current?.querySelectorAll('[data-id]').forEach((item) => observer.observe(item))
    return () => observer.disconnect()
  }, [departments])

  if (departments.length === 0) {
    return (
      <Card label="Departamentos">
        <EmptyState icon="info" title="Nenhum departamento ainda">
          {onOpen ? 'Crie o primeiro departamento e, depois, os times dele.' : 'A administração ainda não montou a estrutura.'}
        </EmptyState>
        <WithoutTeam people={peopleWithoutTeam} onOpen={onOpen} />
      </Card>
    )
  }
  return (
    <div className="zn">
      <div className="zn-map">
        <BubbleMap departments={departments} activeId={activeId} />
      </div>
      <div>
        <ul className="zn-list" aria-label="Departamentos e times" ref={list}>
          {departments.map((department) => (
            <li
              key={department.id}
              data-id={department.id}
              onPointerEnter={() => setActiveId(department.id)}
              onFocus={() => setActiveId(department.id)}
            >
              <DepartmentItem department={department} onOpen={onOpen} />
            </li>
          ))}
        </ul>
        <WithoutTeam people={peopleWithoutTeam} onOpen={onOpen} />
      </div>
    </div>
  )
}

function WithoutTeam({ people, onOpen }: { people: number; onOpen: OnOpen }) {
  if (people === 0) return null
  return (
    <p className="zn-none">
      <strong>Sem time</strong>
      <span>{peopleCount(people)}</span>
      {onOpen && <Link to={paths.colaboradores}>Ver colaboradores</Link>}
    </p>
  )
}

function DepartmentItem({ department, onOpen }: { department: Department; onOpen: OnOpen }) {
  const { id, name, people, teams } = department
  return (
    <>
      <p className="eyebrow">
        {peopleCount(people)} · {plural(teams.length, 'time', 'times')}
      </p>
      <h2>{name}</h2>
      {teams.length > 0 ? (
        <ul className="zn-teams">
          {teams.map((team) => (
            <TeamItem
              key={team.id}
              team={team}
              onEdit={onOpen && (() => onOpen({ kind: 'team', departmentId: id, id: team.id }))}
            />
          ))}
        </ul>
      ) : (
        <p className="muted">Nenhum time ainda.</p>
      )}
      {onOpen && (
        <div className="actions">
          <Button
            variant="ghost"
            size="sm"
            aria-label={`Novo time em ${name}`}
            onClick={() => onOpen({ kind: 'team', departmentId: id })}
          >
            Novo time
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label={`Editar departamento ${name}`}
            onClick={() => onOpen({ kind: 'department', id })}
          >
            Editar departamento
          </Button>
        </div>
      )}
    </>
  )
}

function TeamItem({ team, onEdit }: { team: Team; onEdit: (() => void) | undefined }) {
  return (
    <li>
      <span className="nm">
        {team.name}
        {team.ledByMe && <span className="lv">Você lidera</span>}
        {team.admin && <small>{team.admin.leader ? `Líder: ${team.admin.leader.name}` : 'Sem líder'}</small>}
      </span>
      <span className="qt">{peopleCount(team.people)}</span>
      {onEdit && (
        <Button variant="ghost" size="sm" aria-label={`Editar time ${team.name}`} onClick={onEdit}>
          Editar
        </Button>
      )}
    </li>
  )
}

type CareerProps = {
  positions: Position[]
  /** Cargo escolhido. Vazio: o que tem mais gente. */
  title: string
  onSelect: (title: string) => void
  onOpen: OnOpen
}

function Career({ positions, title, onSelect, onOpen }: CareerProps) {
  const position = choosePosition(positions, title)
  return (
    <Card
      className="career"
      title="Trilha de carreira"
      aside={
        onOpen && (
          <Button variant="ghost" size="sm" onClick={() => onOpen({ kind: 'position' })}>
            Novo cargo
          </Button>
        )
      }
    >
      {position ? (
        <>
          <Field label="Cargo">
            {(control) => (
              <select {...control} value={position.title} onChange={(event) => onSelect(event.target.value)}>
                {positions.map((item) => (
                  <option key={item.title}>{item.title}</option>
                ))}
              </select>
            )}
          </Field>
          <PositionTrack
            position={position}
            onAdd={onOpen && ((level) => onOpen({ kind: 'position', title: position.title, level }))}
            onEdit={onOpen && (({ admin }) => admin && onOpen({ kind: 'salary', id: admin.id }))}
          />
          {onOpen && <p className="small muted before">A remuneração base só aparece para administradores.</p>}
        </>
      ) : (
        <EmptyState icon="info" title="Nenhum cargo ainda">
          {onOpen ? 'Crie o primeiro cargo para poder cadastrar pessoas.' : 'A administração ainda não cadastrou cargos.'}
        </EmptyState>
      )}
    </Card>
  )
}
