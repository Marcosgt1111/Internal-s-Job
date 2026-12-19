import { shortDate, shortMonth, type CareerStep, type NextFeedback, type PendingReview, type Review } from './employees'
import { levels, type Level } from './level'

/** O que a própria pessoa vê em Meu espaço. O backend usa a sessão para saber quem é. */
export type MySpace = {
  name: string
  title: string
  level: Level
  team: string | null
  /** Null quando quem conversa é a administração. */
  leader: string | null
  hireDate: string
  baseSalaryCents: number
  nextFeedback: NextFeedback
  reviews: Review[]
  /** Conversas já registradas, ainda no prazo de correção. */
  pendingReviews: PendingReview[]
  career: CareerStep[]
}

export function firstName(name: string): string {
  return name.trim().split(/\s+/)[0] ?? ''
}

/** "jan/2025 a dez/2025" ou "Desde jan/2025". */
export function periodText({ since, until }: Pick<CareerStep, 'since' | 'until'>): string {
  return until ? `${shortMonth(since)} a ${shortMonth(until)}` : `Desde ${shortMonth(since)}`
}

export type TrackStep = {
  level: Level
  state: 'done' | 'now' | 'ahead' | 'other'
  text: string
}

/**
 * Trilha do cargo atual. Um nível só conta como percorrido se a pessoa esteve nele neste cargo:
 * quem foi admitido como pleno, ou veio de outro cargo, não passou pelo júnior daqui.
 */
export function trackOf({ title, level, career }: Pick<MySpace, 'title' | 'level' | 'career'>): TrackStep[] {
  const current = levels.indexOf(level)
  return levels.map((item, index) => {
    const held = career.find((step) => step.title === title && step.level === item)
    if (index === current) return { level: item, state: 'now', text: held ? periodText(held) : '' }
    if (held) return { level: item, state: 'done', text: periodText(held) }
    if (index === current + 1) return { level: item, state: 'ahead', text: 'Próximo passo' }
    return { level: item, state: 'other', text: '' }
  })
}

/** Cargos que a pessoa teve antes do atual, do mais recente ao mais antigo. */
export function previousPositions({ title, career }: Pick<MySpace, 'title' | 'career'>): CareerStep[] {
  return career.filter((step) => step.title !== title)
}

/** O que foi combinado na última conversa que a pessoa já pode ver. */
export function agreementText({ reviews, pendingReviews }: Pick<MySpace, 'reviews' | 'pendingReviews'>): {
  label: string
  text?: string
} {
  const isWaiting = pendingReviews.length > 0
  const latest = reviews.at(0)
  if (!latest) {
    return {
      label: isWaiting
        ? 'O combinado aparece aqui quando o feedback for liberado.'
        : 'O combinado aparece aqui depois da primeira conversa.',
    }
  }
  if (!latest.improvements) {
    return { label: `A conversa de ${shortDate(latest.date)} não registrou pontos a desenvolver.` }
  }
  // Com uma conversa à espera, esta já não é a última.
  const label = isWaiting ? `Combinado da conversa de ${shortDate(latest.date)}:` : 'Combinado da última conversa:'
  return { label, text: latest.improvements }
}
