import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams, useRevalidator } from 'react-router'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { Field } from '../components/Field'
import { LoadState } from '../components/LoadState'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { api, ApiError, messageOf } from '../lib/api'
import { buttonClass } from '../lib/classes'
import {
  emptyForm,
  fieldOf,
  formFrom,
  missingFields,
  positionLabel,
  requestFrom,
  type EmployeeForm,
  type EmployeeOptions,
  type FormErrors,
  type Profile,
  type ProfileNotice,
} from '../lib/employees'
import { paths } from '../lib/paths'
import { useSession } from '../lib/session'
import { useApi } from '../lib/useApi'

/** Cadastro e edição de colaborador, só para administradores. */
export function ColaboradorFormPage() {
  const { id } = useParams()
  return id === undefined ? <NewEmployee /> : <EditEmployee key={id} id={id} />
}

function NewEmployee() {
  const { data: options, error, reload } = useApi<EmployeeOptions>('/employees/options')
  return (
    <>
      <PageHeader
        eyebrow="Pessoas"
        title="Novo colaborador"
        sub="A conta começa sem senha. Depois do cadastro, gere o convite na tela Acessos."
      />
      {options ? (
        <EmployeeFormCard options={options} />
      ) : (
        <LoadState what="o formulário" error={error} onRetry={reload} />
      )}
    </>
  )
}

function EditEmployee({ id }: { id: string }) {
  const options = useApi<EmployeeOptions>('/employees/options')
  const person = useApi<Profile>(`/employees/${encodeURIComponent(id)}`)

  function reload() {
    options.reload()
    person.reload()
  }

  return (
    <>
      <PageHeader eyebrow={person.data?.name ?? 'Pessoas'} title="Editar cadastro" />
      {options.data && person.data ? (
        <EmployeeFormCard options={options.data} person={person.data} />
      ) : (
        <LoadState what="o cadastro" error={person.error ?? options.error} onRetry={reload} />
      )}
    </>
  )
}

function EmployeeFormCard({ options, person }: { options: EmployeeOptions; person?: Profile }) {
  const session = useSession()
  const navigate = useNavigate()
  const { revalidate } = useRevalidator()
  const formElement = useRef<HTMLFormElement>(null)
  const [form, setForm] = useState<EmployeeForm>(() => (person ? formFrom(person) : emptyForm))
  const [errors, setErrors] = useState<FormErrors>({})
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)

  const positionLocked = person?.admin?.canChangePosition === false
  const teamLeftBehind = person?.admin?.leadsTeams.find(
    (team) => team.id === person.admin?.teamId && String(team.id) !== form.teamId,
  )
  const departments = [...new Set(options.teams.map((team) => team.department))]

  // Leva o foco ao primeiro campo com erro.
  useEffect(() => {
    formElement.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  }, [errors])

  function change(field: keyof EmployeeForm, value: string) {
    setForm((current) => ({ ...current, [field]: value }))
  }

  async function save(): Promise<{ id: number; notice: ProfileNotice }> {
    const body = requestFrom(form)
    if (!person) {
      const { id } = await api<{ id: number }>('/employees', { method: 'POST', body })
      return { id, notice: 'created' }
    }
    await api(`/employees/${person.id}`, { method: 'PUT', body })
    // O nome e o e-mail de quem está logado também aparecem fora desta tela.
    if (person.id === session.employeeId) await revalidate()
    return { id: person.id, notice: 'updated' }
  }

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (pending) return
    setError('')
    const missing = missingFields(form)
    setErrors(missing)
    if (Object.keys(missing).length > 0) return

    setPending(true)
    try {
      const { id, notice } = await save()
      // replace: "voltar" leva para a tela anterior, não para o formulário já enviado.
      await navigate(paths.perfil(id), { replace: true, state: notice })
    } catch (cause) {
      const field = cause instanceof ApiError ? fieldOf(cause.code) : undefined
      if (field) setErrors({ [field]: messageOf(cause) })
      else setError(messageOf(cause))
      if (cause instanceof ApiError && cause.status === 401) void revalidate()
    } finally {
      setPending(false)
    }
  }

  function input(field: keyof EmployeeForm, label: string, { type = 'text', help }: { type?: string; help?: string } = {}) {
    return (
      <Field label={label} help={help} error={errors[field]}>
        {(control) => (
          <input
            {...control}
            type={type}
            autoComplete="off"
            value={form[field]}
            onChange={(event) => change(field, event.target.value)}
          />
        )}
      </Field>
    )
  }

  return (
    <Card label="Dados do cadastro">
      <form ref={formElement} className="form" noValidate onSubmit={(event) => void submit(event)}>
        {error && <Note tone="bad">{error}</Note>}
        <div className="grid cols-320">
          {input('name', 'Nome completo')}
          {input('email', 'E-mail', { type: 'email', help: 'É com ele que a pessoa entra no sistema.' })}
          <Field
            label="Cargo e nível"
            error={errors.positionId}
            help={
              positionLocked
                ? 'A pessoa já tem feedback ou promoção: agora o cargo só muda por promoção.'
                : 'Pode ser corrigido até o primeiro feedback ou promoção.'
            }
          >
            {(control) => (
              <select
                {...control}
                disabled={positionLocked}
                value={form.positionId}
                onChange={(event) => change('positionId', event.target.value)}
              >
                <option value="">Escolha o cargo</option>
                {options.positions.map((position) => (
                  <option key={position.id} value={position.id}>
                    {positionLabel(position)}
                  </option>
                ))}
              </select>
            )}
          </Field>
          <Field label="Time">
            {(control) => (
              <select {...control} value={form.teamId} onChange={(event) => change('teamId', event.target.value)}>
                <option value="">Sem time</option>
                {departments.map((department) => (
                  <optgroup key={department} label={department}>
                    {options.teams
                      .filter((team) => team.department === department)
                      .map((team) => (
                        <option key={team.id} value={team.id}>
                          {team.name}
                        </option>
                      ))}
                  </optgroup>
                ))}
              </select>
            )}
          </Field>
          {input('hireDate', 'Admissão', { type: 'date' })}
          {input('studyArea', 'Área de estudo (opcional)')}
          {input('specialization', 'Especialização (opcional)')}
        </div>
        {teamLeftBehind && (
          <Note>
            Esta pessoa lidera o time {teamLeftBehind.name}. Ao salvar, ele fica sem líder e os feedbacks passam a ser
            feitos pela administração.
          </Note>
        )}
        <div className="actions">
          <Button type="submit" aria-disabled={pending}>
            {pending ? 'Salvando...' : person ? 'Salvar alterações' : 'Cadastrar'}
          </Button>
          <Link className={buttonClass('ghost')} to={person ? paths.perfil(person.id) : paths.colaboradores}>
            Cancelar
          </Link>
        </div>
      </form>
    </Card>
  )
}
