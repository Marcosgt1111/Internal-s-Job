import { formatMoney, formatScore, positionLabel, shortDate, type DateWindow, type NextFeedback } from './employees'
import type { ReadyRule } from './dashboard'
import type { Level } from './level'
import { plural } from './text'

/** Mudança aceita: o nível seguinte, pular nível ou outro cargo no mesmo nível. */
export type PromotionKind = 'next' | 'skip' | 'lateral'

export type PromotionPosition = {
  id: number
  title: string
  level: Level
  baseSalaryCents: number
  /** Volta no registro: se a remuneração mudar com a tela aberta, o backend recusa. */
  updatedAt: string
}

export type Trend = {
  kind: 'up' | 'down' | 'stable' | 'few' | 'none'
  last: number | null
  previousAverage: number | null
}

/** A tela "Avaliar promoção". Só administradores a recebem. */
export type PromotionEvaluation = {
  employee: { id: number; name: string; team: string | null; department: string | null; hireDate: string }
  current: PromotionPosition & { since: string; levelSince: string }
  options: Array<PromotionPosition & { kind: PromotionKind }>
  /** Null quando ainda não há data de vigência possível. */
  dateWindow: DateWindow | null
  evidence: {
    /** No nível atual. */
    reviewCount: number
    averageScore: number | null
    trend: Trend
    recordedReviews: number
    lateGaps: number
    nextFeedback: NextFeedback
    missing: Array<'last_level' | 'average' | 'reviews' | 'months'>
    readyRule: ReadyRule
  }
}

/** Dados de uma promoção que só administradores veem na trajetória. */
export type PromotionRecord = {
  promotionId: number
  /** Null nas promoções registradas antes de o sistema guardar quem e quanto. */
  promotedBy: string | null
  oldSalaryCents: number | null
  newSalaryCents: number | null
  registeredAt: string
  /** Até quando pode ser anulada; null quando não pode. */
  cancelUntil: string | null
}

export type PromotionForm = { positionId: string; effectiveDate: string; justification: string }
export type PromotionErrors = Partial<Record<keyof PromotionForm, string>>

const maxJustification = 4000
export const maxReason = 1000

/** Começa sem cargo escolhido e com a data de hoje, o último dia aceito. */
export function initialPromotion(window: DateWindow | null): PromotionForm {
  return { positionId: '', effectiveDate: window?.maxDate ?? '', justification: '' }
}

export function isChanged(form: PromotionForm, initial: PromotionForm): boolean {
  return (Object.keys(form) as Array<keyof PromotionForm>).some((field) => form[field] !== initial[field])
}

/** Vazio também quando só há espaços ou caracteres invisíveis, como no backend. */
export function isBlank(text: string): boolean {
  return text.replace(/[\s\p{Cf}]/gu, '') === ''
}

function lengthOf(text: string): number {
  return [...text.trim()].length
}

/** Confere o que falta. Datas, cargos e permissões são conferidos de novo pelo backend. */
export function promotionErrors(form: PromotionForm): PromotionErrors {
  const errors: PromotionErrors = {}
  if (!form.positionId) errors.positionId = 'Escolha o cargo proposto.'
  if (!form.effectiveDate) errors.effectiveDate = 'Informe a data de vigência.'
  if (isBlank(form.justification)) errors.justification = 'A justificativa é obrigatória.'
  const excess = lengthOf(form.justification) - maxJustification
  if (excess > 0) errors.justification = `Use até 4.000 caracteres. Há ${excess.toLocaleString('pt-BR')} a mais.`
  return errors
}

/** Erros dos campos que o backend devolve com código próprio. */
export function promotionFieldOf(code: string): keyof PromotionForm | undefined {
  return ({ invalid_date: 'effectiveDate', invalid_justification: 'justification', invalid_position: 'positionId' } as const)[
    code as 'invalid_date'
  ]
}

/** O corpo do registro, com o que estava na tela para o backend perceber mudanças. */
export function promotionRequest(form: PromotionForm, evaluation: PromotionEvaluation) {
  const proposed = evaluation.options.find((option) => String(option.id) === form.positionId)
  return {
    positionId: Number(form.positionId),
    effectiveDate: form.effectiveDate,
    justification: form.justification,
    currentPositionId: evaluation.current.id,
    currentUpdatedAt: evaluation.current.updatedAt,
    proposedUpdatedAt: proposed?.updatedAt,
  }
}

/** "+ R$ 5.600,00 (+57%)". Sem a porcentagem quando a remuneração atual é zero. */
export function differenceText(from: number, to: number): string {
  const diff = to - from
  if (diff === 0) return 'Mesma remuneração'
  const percent = from > 0 ? ` (+${Math.round((diff / from) * 100).toLocaleString('pt-BR')}%)` : ''
  return `+ ${formatMoney(diff)}${percent}`
}

/** A mesma diferença em uma frase, para leitores de tela. */
export function differenceSentence(from: number, to: number): string {
  const diff = to - from
  if (diff === 0) return 'A remuneração continua a mesma.'
  const percent = from > 0 ? `, ${Math.round((diff / from) * 100).toLocaleString('pt-BR')}%` : ''
  return `Aumento de ${formatMoney(diff)}${percent}.`
}

/** "1 ano e 11 meses", "3 meses" ou "menos de 1 mês", de since até today. */
export function durationText(since: string, today: string): string {
  const [y1 = 0, m1 = 0, d1 = 0] = since.split('-').map(Number)
  const [y2 = 0, m2 = 0, d2 = 0] = today.split('-').map(Number)
  const months = Math.max(0, (y2 - y1) * 12 + (m2 - m1) - (d2 < d1 ? 1 : 0))
  const years = Math.floor(months / 12)
  const rest = months % 12
  if (years === 0) return rest === 0 ? 'menos de 1 mês' : plural(rest, 'mês', 'meses')
  if (rest === 0) return plural(years, 'ano', 'anos')
  return `${plural(years, 'ano', 'anos')} e ${plural(rest, 'mês', 'meses')}`
}

/** Hoje no relógio de quem usa a tela, como "2026-12-20". */
export function todayISO(now = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

/** Data e hora do backend como "20/12/2026", no fuso de quem usa a tela. */
export function localDate(timestamp: string): string {
  return new Date(timestamp).toLocaleDateString('pt-BR')
}

/** Opção da lista: "Desenvolvedor Sênior · R$ 15.400,00". */
export function optionLabel(option: PromotionPosition): string {
  return `${positionLabel(option)} · ${formatMoney(option.baseSalaryCents)}`
}

export const kindGroups: Array<{ kind: PromotionKind; label: string }> = [
  { kind: 'next', label: 'Próximo nível' },
  { kind: 'skip', label: 'Pula nível' },
  { kind: 'lateral', label: 'Outro cargo no mesmo nível' },
]

/** Aviso sobre o tipo de mudança escolhido, ou nada quando é o caminho comum. */
export function kindNote(kind: PromotionKind | undefined): string | undefined {
  if (kind === 'skip') return 'Esta mudança pula um nível ou mais. Confirme que é intencional.'
  if (kind === 'lateral')
    return 'Troca de cargo no mesmo nível: o tempo e os feedbacks no nível atual continuam contando.'
  return undefined
}

export function trendView({ kind, last, previousAverage }: Trend): { label: string; detail: string } {
  if (kind === 'none') return { label: 'Sem dados', detail: 'Nenhum feedback no nível atual' }
  if (kind === 'few') return { label: 'Poucos dados', detail: `Um feedback no nível atual, nota ${last ?? ''}` }
  const detail = `Última nota ${last ?? ''}, contra ${formatScore(previousAverage ?? 0)} de média antes`
  const label = kind === 'up' ? 'Subindo' : kind === 'down' ? 'Caindo' : 'Estável'
  return { label, detail }
}

/** Média com uma casa, como no resto do sistema. */
export function averageText(average: number | null): string {
  return average === null ? 'Sem nota' : formatScore(average)
}

export function lateText(lateGaps: number, recorded: number): string {
  if (recorded < 2) return 'Ainda não há intervalo entre feedbacks para conferir'
  if (lateGaps === 0) return 'Nenhum atraso entre os feedbacks registrados'
  return `${plural(lateGaps, 'intervalo passou', 'intervalos passaram')} de 6 meses`
}

/** O que falta para a pessoa estar entre os prontos para subir. */
export function missingTexts(
  missing: PromotionEvaluation['evidence']['missing'],
  rule: ReadyRule,
  reviewCount: number,
): string[] {
  return missing.map((item) => {
    switch (item) {
      case 'last_level':
        return 'Já está no último nível: só cabe outro cargo no mesmo nível.'
      case 'average':
        return reviewCount === 0
          ? 'Ainda não tem feedback no nível atual.'
          : `Média abaixo de ${formatScore(rule.minAverage)} no nível atual.`
      case 'reviews':
        return `Menos de ${rule.minReviews} feedbacks no nível atual.`
      case 'months':
        return `Menos de ${rule.minMonths} meses no nível atual.`
    }
  })
}

/** Resumo da confirmação. */
export function confirmationText(name: string, from: PromotionPosition, to: PromotionPosition, date: string): string {
  return `${name} passa de ${positionLabel(from)} para ${positionLabel(to)}, com vigência em ${shortDate(date)}.`
}
