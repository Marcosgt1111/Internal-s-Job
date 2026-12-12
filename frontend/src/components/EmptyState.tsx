import type { ReactNode } from 'react'
import { cx } from '../lib/classes'
import type { IconName } from '../lib/icons'
import { Icon } from './Icon'

type EmptyStateProps = {
  icon: IconName
  tone?: 'neutral' | 'ok' | 'bad'
  title: string
  children: ReactNode
  action?: ReactNode
}

/** Estado vazio ou de erro de uma área: diz o que houve e o que fazer. */
export function EmptyState({ icon, tone = 'neutral', title, children, action }: EmptyStateProps) {
  return (
    <div className="empty" role={tone === 'bad' ? 'alert' : undefined}>
      <span className={cx('ring', tone !== 'neutral' && tone)}>
        <Icon name={icon} />
      </span>
      <strong>{title}</strong>
      <p>{children}</p>
      {action}
    </div>
  )
}
