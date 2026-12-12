import { statusView, type FeedbackStatus } from '../lib/feedbackStatus'
import { Icon } from './Icon'

/** Status do feedback: cor, ícone e texto, sempre os três. */
export function StatusBadge({ status }: { status: FeedbackStatus }) {
  const view = statusView(status)
  return (
    <span className={`st ${view.className}`}>
      <Icon name={view.icon} className="" />
      {view.label}
    </span>
  )
}
