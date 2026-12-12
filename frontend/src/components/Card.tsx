import { useId, type ReactNode } from 'react'
import { cx } from '../lib/classes'

type CardProps = {
  title?: string
  /** Link ou texto curto à direita do título. */
  aside?: ReactNode
  /** Nome para leitores de tela quando o card não tem título visível. */
  label?: string
  className?: string
  children: ReactNode
}

export function Card({ title, aside, label, className, children }: CardProps) {
  const headingId = useId()
  return (
    <section
      className={cx('card', className)}
      aria-labelledby={title ? headingId : undefined}
      aria-label={title ? undefined : label}
    >
      {title && (
        <div className="card-h">
          <h2 id={headingId}>{title}</h2>
          {aside}
        </div>
      )}
      {children}
    </section>
  )
}
