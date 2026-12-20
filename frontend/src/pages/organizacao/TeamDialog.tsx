import { useState } from 'react'
import { Field } from '../../components/Field'
import { FormDialog } from '../../components/FormDialog'
import { Note } from '../../components/Note'
import { api } from '../../lib/api'
import type { EmployeeSummary } from '../../lib/employees'
import type { Department, Team } from '../../lib/organization'
import { useApi } from '../../lib/useApi'
import { useSave, type DialogProps } from './useSave'

type TeamDialogProps = DialogProps & {
  departments: Department[]
  /** Departamento atual do time, ou onde o novo será criado. */
  departmentId: number
  /** Sem time, cria um novo. */
  team?: Team
  onDelete?: () => void
}

export function TeamDialog({ departments, departmentId, team, onDelete, onSaved, onReload, onClose }: TeamDialogProps) {
  const leader = team?.admin?.leader ?? null
  const [name, setName] = useState(team?.name ?? '')
  const [department, setDepartment] = useState(String(departmentId))
  const [leaderId, setLeaderId] = useState(String(leader?.id ?? ''))
  const people = useApi<EmployeeSummary[]>('/employees')
  const { pending, errors, error, isStale, check, save } = useSave()
  const isLoadingPeople = !people.data && !people.error

  // A API ordena pelo prazo do feedback; para achar alguém, melhor pelo nome.
  const candidates = (people.data ?? [])
    .filter(({ isActive }) => isActive)
    .toSorted((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
  const chosen = candidates.find(({ id }) => String(id) === leaderId)

  async function submit() {
    if (!check(name.trim() ? {} : { name: 'Informe o nome.' })) return
    const body = { name, departmentId: Number(department), leaderId: leaderId ? Number(leaderId) : null }
    const saved = await save(() =>
      team
        ? api(`/teams/${team.id}`, { method: 'PUT', body: { ...body, updatedAt: team.admin?.updatedAt } })
        : api('/teams', { method: 'POST', body }),
    )
    if (saved) onSaved(team ? 'Time atualizado.' : 'Time criado.')
  }

  return (
    <FormDialog
      title={team ? 'Editar time' : 'Novo time'}
      submitLabel={team ? 'Salvar' : 'Criar time'}
      pending={pending}
      errors={errors}
      error={error}
      onReload={isStale ? onReload : undefined}
      onDelete={onDelete}
      deleteLabel="Excluir time"
      onSubmit={() => void submit()}
      onClose={onClose}
    >
      <Field label="Nome do time" error={errors.name}>
        {(control) => (
          <input
            {...control}
            type="text"
            autoComplete="off"
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
        )}
      </Field>
      <Field label="Departamento">
        {(control) => (
          <select {...control} value={department} onChange={(event) => setDepartment(event.target.value)}>
            {departments.map((item) => (
              <option key={item.id} value={item.id}>
                {item.name}
              </option>
            ))}
          </select>
        )}
      </Field>
      <Field
        label="Líder"
        help={isLoadingPeople ? 'Carregando pessoas…' : 'Qualquer pessoa com conta ativa, mesmo de outro time.'}
        error={errors.leader ?? (people.error && 'Não conseguimos carregar as pessoas. Feche e abra de novo.')}
      >
        {(control) => (
          <select {...control} value={leaderId} onChange={(event) => setLeaderId(event.target.value)}>
            <option value="">Sem líder</option>
            {/* O líder atual aparece mesmo antes de a lista chegar. */}
            {leader && !candidates.some(({ id }) => id === leader.id) && <option value={leader.id}>{leader.name}</option>}
            {candidates.map((person) => (
              <option key={person.id} value={person.id}>
                {person.name} · {person.team ?? 'Sem time'}
              </option>
            ))}
          </select>
        )}
      </Field>
      {team && leaderId !== String(leader?.id ?? '') && (
        <Note>
          A troca vale assim que você salvar.{' '}
          {chosen
            ? `${chosen.name} passa a ver e avaliar as pessoas do time.`
            : 'O time fica sem líder, e os feedbacks passam a ser feitos pela administração.'}
          {leader && ` ${leader.name} deixa de liderar este time.`}
        </Note>
      )}
    </FormDialog>
  )
}
