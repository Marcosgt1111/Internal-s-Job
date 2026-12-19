import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useBlocker, useParams } from 'react-router'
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
import { ReviewText } from '../components/ReviewText'
import { ScoreScale } from '../components/ScoreScale'
import { StatusBadge } from '../components/StatusBadge'
import { api, ApiError, messageOf } from '../lib/api'
import { buttonClass } from '../lib/classes'
import { longDate, positionLabel, type DateWindow, type Profile, type Review } from '../lib/employees'
import {
  counterText,
  dueSentence,
  feedbackErrors,
  feedbackFieldOf,
  initialFeedback,
  isChanged,
  nextFeedbackText,
  type FeedbackErrors,
  type FeedbackForm,
  type SavedFeedback,
} from '../lib/feedback'
import { paths } from '../lib/paths'
import { useApi } from '../lib/useApi'

/** Registro de um feedback ou, com reviewId no endereço, correção do último. */
export function FeedbackFormPage() {
  const { id = '', reviewId } = useParams()
  const { data: person, error, reload } = useApi<Profile>(`/employees/${encodeURIComponent(id)}`)
  const title = reviewId ? 'Corrigir feedback' : 'Registrar feedback'

  if (!person) {
    return (
      <>
        <PageHeader eyebrow="Ciclo de feedback" title={title} />
        {error?.status === 404 ? (
          <Unavailable title="Pessoa não encontrada">
            O endereço pode estar errado ou esta pessoa não faz parte do seu time.
          </Unavailable>
        ) : (
          <LoadState what="o formulário" error={error} onRetry={reload} />
        )}
      </>
    )
  }

  const index = reviewId ? person.reviews.findIndex((review) => String(review.id) === reviewId) : -1
  const review = person.reviews[index]
  const dates = reviewId ? review?.editWindow : person.newReviewWindow
  if (!dates) {
    return (
      <>
        <PageHeader eyebrow={<PersonLine person={person} />} title={title} />
        {reviewId ? (
          <Unavailable title="Este feedback não pode ser corrigido" person={person}>
            Só quem registrou corrige, em até 24 horas e enquanto ele for o último da pessoa.
          </Unavailable>
        ) : (
          <Unavailable title="Você não pode registrar este feedback agora" person={person}>
            Quem avalia é o líder do time ou, para quem não tem líder, a administração. A conta precisa estar ativa, e
            cada pessoa recebe no máximo um feedback por dia.
          </Unavailable>
        )}
      </>
    )
  }
  return (
    <FeedbackEditor
      key={`${id} ${reviewId}`}
      title={title}
      person={person}
      dates={dates}
      review={review}
      // A lista vem do mais recente para o mais antigo. Num registro novo, index é -1.
      previous={person.reviews[index + 1]}
    />
  )
}

function PersonLine({ person }: { person: Profile }) {
  return (
    <>
      <Link to={paths.perfil(person.id)}>{person.name}</Link>
      {` · ${positionLabel(person)} · ${person.team ?? 'Sem time'}`}
    </>
  )
}

function Unavailable({ title, person, children }: { title: string; person?: Profile; children: string }) {
  return (
    <Card label={title}>
      <EmptyState
        icon="info"
        title={title}
        action={
          <Link className={buttonClass('ghost', 'sm')} to={person ? paths.perfil(person.id) : paths.novoFeedback}>
            {person ? 'Voltar ao perfil' : 'Escolher outra pessoa'}
          </Link>
        }
      >
        {children}
      </EmptyState>
    </Card>
  )
}

type FeedbackEditorProps = {
  title: string
  person: Profile
  dates: DateWindow
  /** Feedback em correção. Sem ele, é um registro novo. */
  review: Review | undefined
  previous: Review | undefined
}

function FeedbackEditor({ title, person, dates, review, previous }: FeedbackEditorProps) {
  const formElement = useRef<HTMLFormElement>(null)
  const [initial] = useState(() => initialFeedback(dates, review))
  const [form, setForm] = useState(initial)
  const [errors, setErrors] = useState<FeedbackErrors>({})
  const [refusals, setRefusals] = useState(0)
  const [error, setError] = useState('')
  const [pending, setPending] = useState(false)
  const [sessionEnded, setSessionEnded] = useState(false)
  const [saved, setSaved] = useState<SavedFeedback>()
  const blocker = useUnsavedWarning(!saved && isChanged(form, initial))

  // A cada recusa, leva o foco ao primeiro campo com erro. Não depende de errors: corrigir um
  // campo tiraria o foco dele.
  useEffect(() => {
    formElement.current?.querySelector<HTMLElement>('.invalid input, .invalid textarea')?.focus()
  }, [refusals])

  function change<K extends keyof FeedbackForm>(field: K, value: FeedbackForm[K]) {
    setForm((current) => ({ ...current, [field]: value }))
    setErrors((current) => ({ ...current, [field]: undefined }))
  }

  function refuse(found: FeedbackErrors) {
    setErrors(found)
    setRefusals((current) => current + 1)
  }

  async function save() {
    setPending(true)
    try {
      setSaved(
        review
          ? await api<SavedFeedback>(`/reviews/${review.id}`, { method: 'PUT', body: form })
          : await api<SavedFeedback>(`/employees/${person.id}/reviews`, { method: 'POST', body: form }),
      )
    } catch (cause) {
      const field = cause instanceof ApiError ? feedbackFieldOf(cause.code) : undefined
      if (field) refuse({ [field]: messageOf(cause) })
      else if (cause instanceof ApiError && cause.status === 401) setSessionEnded(true)
      else setError(saveErrorText(cause))
    } finally {
      setPending(false)
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (pending) return
    setError('')
    const found = feedbackErrors(form)
    if (Object.keys(found).length > 0) refuse(found)
    else void save()
  }

  function textArea(field: 'deliveries' | 'strengths' | 'improvements', label: string, placeholder: string) {
    return (
      <Field label={label} help={counterText(form[field])} error={errors[field]}>
        {(control) => (
          <textarea
            {...control}
            placeholder={placeholder}
            value={form[field]}
            onChange={(event) => change(field, event.target.value)}
          />
        )}
      </Field>
    )
  }

  return (
    <>
      <PageHeader
        avatar={<Avatar name={person.name} size="lg" />}
        eyebrow={<PersonLine person={person} />}
        title={title}
        sub={saved ? undefined : review ? 'A correção substitui o texto salvo.' : dueSentence(person.nextFeedback)}
        actions={<StatusBadge status={(saved ?? person).nextFeedback.status} />}
      />
      {saved ? (
        <SavedNote person={person} saved={saved} corrected={review !== undefined} />
      ) : (
        <div className="split">
          <Card className="main" label={`Feedback de ${person.name}`}>
            <form ref={formElement} className="form" noValidate onSubmit={submit}>
              <div className="date-field">
                <Field label="Data da conversa" error={errors.date}>
                  {(control) => (
                    <input
                      {...control}
                      type="date"
                      min={dates.minDate}
                      max={dates.maxDate}
                      value={form.date}
                      onChange={(event) => change('date', event.target.value)}
                    />
                  )}
                </Field>
              </div>
              <ScoreScale
                legend="Nota do ciclo"
                name="score"
                value={form.score}
                onChange={(score) => change('score', score)}
                help="Uma nota inteira por conversa. A média aparece na lista de colaboradores."
                error={errors.score}
              />
              {textArea('deliveries', 'Entregas do período', 'O que foi entregue neste ciclo e qual foi o impacto')}
              {textArea('strengths', 'Pontos fortes (opcional)', 'Comportamentos e habilidades que vale reconhecer')}
              {textArea('improvements', 'Pontos a desenvolver (opcional)', 'O que combinar para o próximo ciclo')}
              {/* Junto do botão: no topo, ficaria fora da tela de quem acabou de salvar. */}
              {error && <Note tone="bad">{error}</Note>}
              <div className="actions">
                <Button type="submit" aria-disabled={pending}>
                  {pending ? 'Salvando...' : review ? 'Salvar correção' : 'Salvar feedback'}
                </Button>
                <Link className={buttonClass('ghost')} to={paths.perfil(person.id)}>
                  Cancelar
                </Link>
              </div>
            </form>
          </Card>
          <PreviousCard previous={previous} />
        </div>
      )}
      {sessionEnded && (
        <ReloginDialog
          confirmLabel="Entrar e salvar"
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
          <p>O que você escreveu sobre {person.name} será perdido.</p>
        </ConfirmDialog>
      )}
    </>
  )
}

/** Avisa antes de trocar de tela, recarregar ou fechar a aba com texto não salvo. */
function useUnsavedWarning(unsaved: boolean) {
  useEffect(() => {
    if (!unsaved) return
    const warn = (event: BeforeUnloadEvent) => event.preventDefault()
    addEventListener('beforeunload', warn)
    return () => removeEventListener('beforeunload', warn)
  }, [unsaved])
  return useBlocker(
    ({ currentLocation, nextLocation }) => unsaved && currentLocation.pathname !== nextLocation.pathname,
  )
}

/** Só afirma que nada foi salvo quando o backend recusou: sem resposta, não há como saber. */
function saveErrorText(cause: unknown): string {
  if (!(cause instanceof ApiError) || ![403, 404, 409].includes(cause.status)) return messageOf(cause)
  const reason =
    cause.status === 404
      ? 'Esta pessoa não está mais ao seu alcance: pode ter mudado de time ou sido desativada.'
      : cause.message
  return `Nada foi salvo. ${reason} O texto continua aqui, para você copiar se precisar.`
}

function SavedNote({ person, saved, corrected }: { person: Profile; saved: SavedFeedback; corrected: boolean }) {
  const element = useRef<HTMLDivElement>(null)
  // O formulário sai da tela: o foco vai para a confirmação, que assim também é lida em voz alta.
  useEffect(() => element.current?.focus(), [])
  return (
    <div ref={element} className="saved" tabIndex={-1}>
      <Note tone="ok">
        <strong>
          Feedback de {person.name} {corrected ? 'corrigido' : 'registrado'}.
        </strong>
        <br />
        <span className="muted">{nextFeedbackText(saved.nextFeedback)}</span>
        <div className="actions">
          <Link className={buttonClass('solid', 'sm')} to={paths.perfil(person.id)}>
            Voltar ao perfil
          </Link>
          {!corrected && (
            <Link className={buttonClass('ghost', 'sm')} to={paths.novoFeedback}>
              Registrar outro
            </Link>
          )}
          <Link className={buttonClass('ghost', 'sm')} to={paths.painel}>
            Ir para o painel
          </Link>
        </div>
      </Note>
    </div>
  )
}

function PreviousCard({ previous }: { previous: Review | undefined }) {
  if (!previous) {
    return (
      <Card className="side" title="Feedback anterior">
        <p className="small muted gap-top">Este é o primeiro feedback desta pessoa.</p>
      </Card>
    )
  }
  return (
    <Card
      className="side"
      title="Feedback anterior"
      aside={
        <span className="small muted">
          {longDate(previous.date)} · Nota {previous.score}
        </span>
      }
    >
      <ReviewText review={previous} />
      {previous.improvements && (
        <Note>Comece retomando o ponto a desenvolver. Assim cada conversa continua a anterior.</Note>
      )}
    </Card>
  )
}
