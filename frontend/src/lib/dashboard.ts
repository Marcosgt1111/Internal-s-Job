import { formatScore, type NextFeedback } from './employees'
import { levelLabel, levels, type Level } from './level'
import { plural } from './text'

export type UpcomingPerson = {
  id: number
  name: string
  title: string
  level: Level
  team: string | null
  /** Null quando quem avalia é a administração. */
  leader: string | null
  /** Se quem está logado pode registrar um feedback agora. */
  canReview: boolean
  nextFeedback: NextFeedback
}

export type ReadyPerson = {
  id: number
  name: string
  team: string | null
  level: Level
  nextLevel: Level
  /** Só dos feedbacks no nível atual. */
  averageScore: number
  /** Se quem está logado pode registrar a promoção: só administradores. */
  canPromote: boolean
}

export type ReadyRule = { minAverage: number; minReviews: number; minMonths: number }

/** Resumo das pessoas que quem está logado pode ver. O backend decide quem entra. */
export type Dashboard = {
  today: string
  totals: { overdue: number; dueSoon: number; ok: number; active: number }
  departments: number
  teamsLed: number
  /** Só os níveis com alguém. */
  levels: Partial<Record<Level, number>>
  upcoming: UpcomingPerson[]
  ready: ReadyPerson[]
  readyRule: ReadyRule
}

/** Situação do ciclo em uma frase, no cabeçalho do Painel. */
export function summaryText({ overdue, dueSoon }: Dashboard['totals']): string {
  if (overdue === 0 && dueSoon === 0) return 'Nenhum feedback atrasado nem vencendo nos próximos 30 dias.'
  const late = overdue === 0 ? 'Nenhum feedback atrasado' : plural(overdue, 'feedback atrasado', 'feedbacks atrasados')
  return `${late} e ${dueSoon === 0 ? 'nenhum' : dueSoon} vencendo nos próximos 30 dias.`
}

/** Onde estão as pessoas contadas: departamentos para administradores, times para líderes. */
export function scopeText({ departments, teamsLed }: Dashboard, isAdmin: boolean): string {
  if (isAdmin) return `Em ${plural(departments, 'departamento', 'departamentos')}`
  return teamsLed === 1 ? 'No seu time' : `Nos seus ${teamsLed} times`
}

export function readyRuleText({ minAverage, minReviews, minMonths }: ReadyRule): string {
  return `Média de ${formatScore(minAverage)} ou mais em pelo menos ${minReviews} feedbacks e ${minMonths} meses ou mais no nível atual`
}

/** Os quatro níveis, na ordem da carreira, mesmo os que estão sem ninguém. */
export function levelBars(counts: Dashboard['levels']) {
  const max = Math.max(1, ...Object.values(counts))
  return levels.map((level) => {
    const count = counts[level] ?? 0
    return { level, label: levelLabel(level), count, share: count / max }
  })
}
