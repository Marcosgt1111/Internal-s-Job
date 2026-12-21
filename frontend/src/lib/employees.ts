import type { FeedbackStatus } from './feedbackStatus'
import { levelLabel, type Level } from './level'
import type { PromotionRecord } from './promotion'
import { matchesText } from './text'

/** Datas chegam como "2026-12-24", sem horário. */
export type NextFeedback = {
  dueDate: string
  status: FeedbackStatus
  daysUntilDue: number
}

/** Datas que o backend aceita para a conversa, do primeiro ao último dia. */
export type DateWindow = { minDate: string; maxDate: string }

export type EmployeeSummary = {
  id: number
  name: string
  title: string
  level: Level
  team: string | null
  studyArea: string
  hireDate: string
  isActive: boolean
  /** Média dos feedbacks, ou null para quem ainda não tem nenhum. */
  averageScore: number | null
  /** Se quem está logado pode registrar um feedback agora. */
  canReview: boolean
  nextFeedback: NextFeedback
}

export type Review = {
  id: number
  date: string
  score: number
  reviewer: string
  deliveries: string
  strengths: string
  improvements: string
  /** Null quando quem está logado não pode corrigir. */
  editWindow: DateWindow | null
}

/** Conversa já registrada que a própria pessoa ainda não pode ler. */
export type PendingReview = {
  date: string
  /** Data e hora no fuso do sistema, como "2026-12-19T15:42:10-03:00". */
  visibleFrom: string
}

export type CareerStep = {
  title: string
  level: Level
  since: string
  until: string | null
  justification?: string
  /** Só para administradores, nos cargos que vieram de uma promoção. */
  promotion?: PromotionRecord
}

export type Profile = {
  id: number
  name: string
  title: string
  level: Level
  team: string | null
  department: string | null
  leader: string | null
  hireDate: string
  studyArea: string
  specialization: string
  isActive: boolean
  nextFeedback: NextFeedback
  /** Null quando quem está logado não pode avaliar esta pessoa agora. */
  newReviewWindow: DateWindow | null
  reviews: Review[]
  /** Só vem preenchida no próprio perfil. */
  pendingReviews: PendingReview[]
  career: CareerStep[]
  /** O backend só envia para administradores. */
  admin?: {
    userId: number
    email: string
    hasPassword: boolean
    baseSalaryCents: number
    teamId: number | null
    positionId: number
    canChangePosition: boolean
    /** Conta ativa e não é quem está logado. */
    canPromote: boolean
    leadsTeams: { id: number; name: string }[]
  }
}

export type EmployeeOptions = {
  teams: { id: number; name: string; department: string }[]
  positions: { id: number; title: string; level: Level }[]
}

type Filters = { query: string; level: Level | 'all'; isActive: boolean }

export function filterEmployees(people: ReadonlyArray<EmployeeSummary>, { query, level, isActive }: Filters) {
  return people.filter(
    (person) =>
      person.isActive === isActive &&
      (level === 'all' || person.level === level) &&
      matchesText([person.name, person.title, person.studyArea, person.team ?? ''].join(' '), query),
  )
}

export function peopleCount(count: number): string {
  return count === 1 ? '1 pessoa' : `${count} pessoas`
}

export function positionLabel({ title, level }: { title: string; level: Level }): string {
  return `${title} ${levelLabel(level)}`
}

export function dueText(days: number): string {
  if (days === 0) return 'Vence hoje'
  const amount = Math.abs(days) === 1 ? '1 dia' : `${Math.abs(days)} dias`
  return days < 0 ? `Venceu há ${amount}` : `Em ${amount}`
}

export function formatScore(score: number): string {
  return score.toLocaleString('pt-BR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
}

export function formatMoney(cents: number): string {
  return (cents / 100).toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' })
}

const months = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']

/** "2022-10-03" vira "out/2022". */
export function shortMonth(date: string): string {
  const [year, month] = date.split('-')
  return `${months[Number(month) - 1]}/${year}`
}

/** "2026-12-24" vira "24/12/2026". */
export function shortDate(date: string): string {
  return date.split('-').reverse().join('/')
}

/** "2026-12-24" vira "24 de dezembro de 2026". */
export function longDate(date: string): string {
  // Em UTC, como foi lida: no fuso local, a data poderia voltar um dia.
  return new Date(`${date}T00:00:00Z`).toLocaleDateString('pt-BR', { dateStyle: 'long', timeZone: 'UTC' })
}

/** "aparece aqui a partir de 19/12 às 15h42", na hora que o backend informou. */
export function pendingText({ visibleFrom }: PendingReview): string {
  const [date = '', time = ''] = visibleFrom.split('T')
  const [, month, day] = date.split('-')
  return `aparece aqui a partir de ${day}/${month} às ${time.slice(0, 5).replace(':', 'h')}`
}

/** Campos do formulário de cadastro. Os selects guardam o id como texto; vazio é "nenhum". */
export type EmployeeForm = {
  name: string
  email: string
  hireDate: string
  teamId: string
  positionId: string
  studyArea: string
  specialization: string
}

export type FormErrors = Partial<Record<keyof EmployeeForm, string>>

export const emptyForm: EmployeeForm = {
  name: '',
  email: '',
  hireDate: '',
  teamId: '',
  positionId: '',
  studyArea: '',
  specialization: '',
}

export function formFrom(person: Profile): EmployeeForm {
  return {
    name: person.name,
    email: person.admin?.email ?? '',
    hireDate: person.hireDate,
    teamId: String(person.admin?.teamId ?? ''),
    positionId: String(person.admin?.positionId ?? ''),
    studyArea: person.studyArea,
    specialization: person.specialization,
  }
}

/** Confere só o que falta preencher. As demais regras são do backend. */
export function missingFields(form: EmployeeForm): FormErrors {
  const errors: FormErrors = {}
  if (!form.name.trim()) errors.name = 'Informe o nome.'
  if (!form.email.trim()) errors.email = 'Informe o e-mail.'
  if (!form.hireDate) errors.hireDate = 'Informe a data de admissão.'
  if (!form.positionId) errors.positionId = 'Escolha o cargo.'
  return errors
}

export function requestFrom(form: EmployeeForm) {
  return { ...form, teamId: form.teamId ? Number(form.teamId) : null, positionId: Number(form.positionId) }
}

const fieldByCode: Record<string, keyof EmployeeForm> = {
  invalid_name: 'name',
  invalid_email: 'email',
  email_taken: 'email',
  invalid_hire_date: 'hireDate',
  invalid_study_area: 'studyArea',
  invalid_specialization: 'specialization',
  position_locked: 'positionId',
}

/** Campo a que o erro do backend se refere, se houver um. */
export function fieldOf(code: string): keyof EmployeeForm | undefined {
  return fieldByCode[code]
}

/** Aviso que o formulário deixa para o perfil mostrar. */
export type ProfileNotice = 'created' | 'updated'
