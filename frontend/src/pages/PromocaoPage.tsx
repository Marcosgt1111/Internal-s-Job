import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router'
import { Avatar } from '../components/Avatar'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { EmptyState } from '../components/EmptyState'
import { Field } from '../components/Field'
import { LoadState } from '../components/LoadState'
import { Note } from '../components/Note'
import { PageHeader } from '../components/PageHeader'
import { ReloginDialog } from '../components/ReloginDialog'
import { api, ApiError, messageOf } from '../lib/api'
import { buttonClass } from '../lib/classes'
import { formatMoney, positionLabel, shortDate } from '../lib/employees'
import { paths } from '../lib/paths'
import {
  confirmationText,
  differenceSentence,
  initialPromotion,
  isChanged,
  kindGroups,
  kindNote,
  optionLabel,
  promotionErrors,
  promotionFieldOf,
  promotionRequest,
  todayISO,
  type PromotionErrors,
  type PromotionEvaluation,
  type PromotionForm,
} from '../lib/promotion'
import { useApi } from '../lib/useApi'
import { useUnsavedWarning } from '../lib/useUnsavedWarning'
import { Comparison } from './promocao/Comparison'
import { Evidence } from './promocao/Evidence'

const title = 'Avaliar promoção'

/** Avaliar promoção: comparação, evidências e registro. Só administradores chegam aqui. */
export function PromocaoPage() {
  const { id = '' } = useParams()
  const { data, error, reload } = useApi<PromotionEvaluation>(`/employees/${encodeURIComponent(id)}/promotion`)

  if (!data) {
    // Própria conta, conta desativada ou pessoa inexistente: a mensagem é a do backend.
    const refused = error && [403, 404, 409].includes(error.status)
    return (
      <>
        <PageHeader eyebrow="Carreira" title={title} />
        {refused ? (
          <Unavailable personId={id} title="Esta promoção não pode ser avaliada" text={error.message} />
        ) : (
          <LoadState what="a avaliação" error={error} onRetry={reload} />
        )}
      </>
    )
  }
  return <PromotionEditor key={id} evaluation={data} onReload={reload} />
}

function Unavailable({ personId, title, text }: { personId: string; title: string; text: string }) {
  return (
    <Card label={title}>
      <EmptyState
        icon="info"
        title={title}
        action={
          <Link className={buttonClass('ghost', 'sm')} to={paths.perfil(personId)}>
            Voltar ao perfil
          </Link>
        }
      >
        {text}
      </EmptyState>
    </Card>
  )
}

function PersonLine({ evaluation }: { evaluation: PromotionEvaluation }) {
  const { employee } = evaluation
  return (
    <>
      <Link to={paths.perfil(employee.id)}>{employee.name}</Link>
      {` · ${employee.team ?? 'Sem time'}`}
    </>
  )
}

type EditorProps = { evaluation: PromotionEvaluation; onReload: () => void }

function PromotionEditor({ evaluation, onReload }: EditorProps) {
  const formElement = useRef<HTMLFormElement>(null)
  const [initial] = useState(() => initialPromotion(evaluation.dateWindow))
  const [form, setForm] = useState(initial)
  const [errors, setErrors] = useState<PromotionErrors>({})
  const [refusals, setRefusals] = useState(0)
  const [error, setError] = useState('')
  const [isStale, setIsStale] = useState(false)
  const [pending, setPending] = useState(false)
  const [isConfirming, setIsConfirming] = useState(false)
  const [sessionEnded, setSessionEnded] = useState(false)
  const [saved, setSaved] = useState(false)
  const blocker = useUnsavedWarning(!saved && isChanged(form, initial))
  const { employee, current, options, dateWindow } = evaluation
  const proposed = options.find((option) => String(option.id) === form.positionId)
  const today = dateWindow?.maxDate ?? todayISO()

  useEffect(() => {
    formElement.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  }, [refusals])

  function change<K extends keyof PromotionForm>(field: K, value: PromotionForm[K]) {
    setForm((current) => ({ ...current, [field]: value }))
    setErrors((current) => ({ ...current, [field]: undefined }))
  }

  function refuse(found: PromotionErrors) {
    setErrors(found)
    setRefusals((current) => current + 1)
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (pending) return
    setError('')
    const found = promotionErrors(form)
    // Com os dados atualizados, o cargo escolhido pode ter deixado de ser possível.
    if (form.positionId && !proposed) found.positionId = 'Este cargo não está mais disponível. Escolha outro.'
    if (Object.keys(found).length > 0) refuse(found)
    else setIsConfirming(true)
  }

  async function save() {
    setPending(true)
    setIsStale(false)
    try {
      await api(`/employees/${employee.id}/promotions`, { method: 'POST', body: promotionRequest(form, evaluation) })
      setSaved(true)
    } catch (cause) {
      const code = cause instanceof ApiError ? cause.code : ''
      const field = promotionFieldOf(code)
      if (field) refuse({ [field]: messageOf(cause) })
      else if (cause instanceof ApiError && cause.status === 401) setSessionEnded(true)
      else {
        setError(saveErrorText(cause))
        setIsStale(code === 'stale')
      }
    } finally {
      setPending(false)
      setIsConfirming(false)
    }
  }

  if (saved && proposed) {
    return (
      <>
        <PageHeader avatar={<Avatar name={employee.name} size="lg" />} eyebrow={<PersonLine evaluation={evaluation} />} title={title} />
        <SavedNote evaluation={evaluation} text={confirmationText(employee.name, current, proposed, form.effectiveDate)} />
      </>
    )
  }

  return (
    <>
      <PageHeader
        avatar={<Avatar name={employee.name} size="lg" />}
        eyebrow={<PersonLine evaluation={evaluation} />}
        title={title}
        sub="Compare o cargo atual com o proposto e registre por que a mudança faz sentido."
      />
      <Comparison current={current} proposed={proposed} today={today} />
      <div className="split mt">
        <Card className="main" label={`Promoção de ${employee.name}`}>
          {options.length === 0 ? (
            <NoOptions evaluation={evaluation} />
          ) : !dateWindow ? (
            <Note>
              Ainda não há data de vigência possível: ela precisa ser posterior à admissão, em {shortDate(employee.hireDate)},
              e à última promoção.
            </Note>
          ) : (
            <form ref={formElement} className="form" noValidate onSubmit={submit}>
              <Field label="Cargo proposto" error={errors.positionId}>
                {(control) => (
                  <select {...control} value={proposed ? form.positionId : ''} onChange={(event) => change('positionId', event.target.value)}>
                    <option value="">Escolha um cargo</option>
                    {kindGroups.map(({ kind, label }) => {
                      const group = options.filter((option) => option.kind === kind)
                      return (
                        group.length > 0 && (
                          <optgroup key={kind} label={label}>
                            {group.map((option) => (
                              <option key={option.id} value={option.id}>
                                {optionLabel(option)}
                              </option>
                            ))}
                          </optgroup>
                        )
                      )
                    })}
                  </select>
                )}
              </Field>
              {kindNote(proposed?.kind) && <Note>{kindNote(proposed?.kind)}</Note>}
              <p className="small muted">
                Só aparecem cargos de nível igual ou superior, com remuneração igual ou maior. Falta um cargo? Cadastre em{' '}
                <Link to={paths.organizacao}>Organização</Link>.
              </p>
              <div className="date-field">
                <Field
                  label="Data de vigência"
                  help={`De ${shortDate(dateWindow.minDate)} a ${shortDate(dateWindow.maxDate)}.`}
                  error={errors.effectiveDate}
                >
                  {(control) => (
                    <input
                      {...control}
                      type="date"
                      min={dateWindow.minDate}
                      max={dateWindow.maxDate}
                      value={form.effectiveDate}
                      onChange={(event) => change('effectiveDate', event.target.value)}
                    />
                  )}
                </Field>
              </div>
              <Field
                label="Justificativa"
                help="Cite entregas e feedbacks que sustentam a decisão. O líder da pessoa lê este texto no perfil: não cite salários. A própria pessoa não o vê."
                error={errors.justification}
              >
                {(control) => (
                  <textarea
                    {...control}
                    placeholder="Ex.: Liderou a migração de pagamentos e já atua como referência técnica do time"
                    value={form.justification}
                    onChange={(event) => change('justification', event.target.value)}
                  />
                )}
              </Field>
              {error && (
                <Note tone="bad">
                  {error}{' '}
                  {isStale && (
                    <button
                      type="button"
                      className="link"
                      onClick={() => {
                        setError('')
                        setIsStale(false)
                        onReload()
                      }}
                    >
                      Carregar dados atuais
                    </button>
                  )}
                </Note>
              )}
              <div className="actions">
                <Button type="submit" aria-disabled={pending}>
                  Registrar promoção
                </Button>
                <Link className={buttonClass('ghost')} to={paths.perfil(employee.id)}>
                  Cancelar
                </Link>
              </div>
            </form>
          )}
        </Card>
        <Evidence evaluation={evaluation} />
      </div>
      {isConfirming && proposed && (
        <ConfirmDialog
          title="Registrar promoção?"
          confirmLabel="Registrar promoção"
          pending={pending}
          error=""
          onConfirm={() => void save()}
          onClose={() => setIsConfirming(false)}
        >
          <p>{confirmationText(employee.name, current, proposed, form.effectiveDate)}</p>
          <dl className="facts">
            <div>
              <dt>Remuneração atual</dt>
              <dd>{formatMoney(current.baseSalaryCents)}</dd>
            </div>
            <div>
              <dt>Remuneração nova</dt>
              <dd>{formatMoney(proposed.baseSalaryCents)}</dd>
            </div>
          </dl>
          <p>
            {differenceSentence(current.baseSalaryCents, proposed.baseSalaryCents)} O cargo muda ao salvar, e{' '}
            {employee.name} já vê a mudança em Meu espaço: <strong>converse com a pessoa antes.</strong> Um engano pode ser
            anulado no perfil em até 30 dias.
          </p>
        </ConfirmDialog>
      )}
      {sessionEnded && (
        <ReloginDialog
          confirmLabel="Entrar e registrar"
          onLoggedIn={() => {
            setSessionEnded(false)
            void save()
          }}
          onClose={() => setSessionEnded(false)}
        />
      )}
      {blocker.state === 'blocked' && (
        <ConfirmDialog
          title="Sair sem salvar?"
          confirmLabel="Sair sem salvar"
          pending={false}
          error=""
          onConfirm={() => blocker.proceed()}
          onClose={() => blocker.reset()}
        >
          <p>A promoção de {employee.name} não foi registrada, e o que você escreveu será perdido.</p>
        </ConfirmDialog>
      )}
    </>
  )
}

function NoOptions({ evaluation }: { evaluation: PromotionEvaluation }) {
  const isLast = evaluation.current.level === 'specialist'
  return (
    <EmptyState
      icon="info"
      title="Nenhum cargo disponível"
      action={
        <Link className={buttonClass('ghost', 'sm')} to={paths.organizacao}>
          Ir para Organização
        </Link>
      }
    >
      {isLast
        ? `${evaluation.employee.name} já está no último nível. Só cabe outro cargo de Especialista, com remuneração igual ou maior, e nenhum está cadastrado.`
        : `Não há cargo de nível igual ou superior, com remuneração igual ou maior que a de ${positionLabel(evaluation.current)}. Cadastre o cargo em Organização.`}
    </EmptyState>
  )
}

/** Só afirma que nada foi salvo quando o backend recusou: sem resposta, não há como saber. */
function saveErrorText(cause: unknown): string {
  if (!(cause instanceof ApiError) || ![403, 404, 409].includes(cause.status)) return messageOf(cause)
  return `Nada foi registrado. ${cause.message}`
}

function SavedNote({ evaluation, text }: { evaluation: PromotionEvaluation; text: string }) {
  const element = useRef<HTMLDivElement>(null)
  // O formulário sai da tela: o foco vai para a confirmação, que assim também é lida em voz alta.
  useEffect(() => element.current?.focus(), [])
  return (
    <div ref={element} className="saved" tabIndex={-1}>
      <Note tone="ok">
        <strong>Promoção registrada.</strong>
        <br />
        <span className="muted">{text} O cargo já mudou e a mudança entrou na trajetória.</span>
        <div className="actions">
          <Link className={buttonClass('solid', 'sm')} to={paths.perfil(evaluation.employee.id)}>
            Ver perfil
          </Link>
          <Link className={buttonClass('ghost', 'sm')} to={paths.painel}>
            Ir para o painel
          </Link>
        </div>
      </Note>
    </div>
  )
}
