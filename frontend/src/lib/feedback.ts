import type { Score } from '../components/ScoreScale'
import { longDate, type DateWindow, type NextFeedback, type Review } from './employees'

/** Limite de cada texto, igual ao do backend. */
const maxText = 4000
/** A partir daqui o contador aparece. */
const counterFrom = 3500

export type FeedbackForm = {
  date: string
  score: Score | null
  deliveries: string
  strengths: string
  improvements: string
}

export type FeedbackErrors = Partial<Record<keyof FeedbackForm, string>>

export type SavedFeedback = { id: number; nextFeedback: NextFeedback }

/** Começa no dia de hoje, que é o último dia aceito, ou com o feedback a corrigir. */
export function initialFeedback(window: DateWindow, review?: Review): FeedbackForm {
  if (!review) return { date: window.maxDate, score: null, deliveries: '', strengths: '', improvements: '' }
  const { date, score, deliveries, strengths, improvements } = review
  return { date, score: score as Score, deliveries, strengths, improvements }
}

export function isChanged(form: FeedbackForm, initial: FeedbackForm): boolean {
  return (Object.keys(form) as Array<keyof FeedbackForm>).some((field) => form[field] !== initial[field])
}

/** Conta como o backend: um emoji vale 1, e os espaços das pontas não contam. */
function lengthOf(text: string): number {
  return [...text.trim()].length
}

/** Contador perto do limite. Antes disso, não há o que avisar. */
export function counterText(text: string): string | undefined {
  const length = lengthOf(text)
  if (length < counterFrom) return undefined
  return `${length.toLocaleString('pt-BR')} de ${maxText.toLocaleString('pt-BR')} caracteres`
}

/** Confere o que falta e o tamanho dos textos. As regras de data e de permissão são do backend. */
export function feedbackErrors(form: FeedbackForm): FeedbackErrors {
  const errors: FeedbackErrors = {}
  if (!form.date) errors.date = 'Informe a data da conversa.'
  if (form.score === null) errors.score = 'Escolha uma nota de 1 a 5.'
  if (!form.deliveries.trim()) errors.deliveries = 'Descreva ao menos uma entrega.'
  for (const field of ['deliveries', 'strengths', 'improvements'] as const) {
    const excess = lengthOf(form[field]) - maxText
    if (excess > 0) errors[field] = `Use até 4.000 caracteres. Há ${excess.toLocaleString('pt-BR')} a mais.`
  }
  return errors
}

const fieldByCode: Record<string, keyof FeedbackForm> = {
  invalid_date: 'date',
  date_taken: 'date',
  invalid_score: 'score',
  invalid_deliveries: 'deliveries',
  invalid_strengths: 'strengths',
  invalid_improvements: 'improvements',
}

/** Campo a que o erro do backend se refere, se houver um. */
export function feedbackFieldOf(code: string): keyof FeedbackForm | undefined {
  return fieldByCode[code]
}

/** Prazo do ciclo em uma frase, no cabeçalho do formulário. */
export function dueSentence({ dueDate, daysUntilDue }: NextFeedback): string {
  if (daysUntilDue === 0) return 'O prazo deste ciclo vence hoje.'
  return `O prazo deste ciclo ${daysUntilDue < 0 ? 'venceu' : 'vence'} em ${longDate(dueDate)}.`
}

/** O alerta começa 30 dias antes: numa conversa antiga, ele pode já estar valendo. */
export function nextFeedbackText({ dueDate, status }: NextFeedback): string {
  const alert = status === 'ok' ? 'O alerta aparece 30 dias antes.' : 'O alerta de prazo já está ativo.'
  return `O próximo fica para ${longDate(dueDate)}. ${alert}`
}
