import type { IconName } from './icons'

/** Status do ciclo de feedback, como o backend devolve. */
export type FeedbackStatus = 'ok' | 'due_soon' | 'overdue'

type StatusView = {
  label: string
  icon: IconName
  className: string
}

// Cor, ícone e texto sempre juntos: o status nunca depende só da cor.
const views: Record<FeedbackStatus, StatusView> = {
  ok: { label: 'Em dia', icon: 'ok', className: 'st-ok' },
  due_soon: { label: 'Vence em breve', icon: 'due', className: 'st-due' },
  overdue: { label: 'Atrasado', icon: 'overdue', className: 'st-overdue' },
}

export function statusView(status: FeedbackStatus): StatusView {
  return views[status]
}
