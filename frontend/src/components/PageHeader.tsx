import type { ReactNode } from 'react'

type PageHeaderProps = {
  eyebrow?: ReactNode
  title: string
  sub?: string
  /** Avatar ao lado do título. */
  avatar?: ReactNode
  actions?: ReactNode
}

export function PageHeader({ eyebrow, title, sub, avatar, actions }: PageHeaderProps) {
  return (
    <div className="head">
      <div className={avatar ? 'person' : undefined}>
        {avatar}
        <div>
          {eyebrow && <p className="eyebrow">{eyebrow}</p>}
          <h1>{title}</h1>
          {sub && <p className="sub">{sub}</p>}
        </div>
      </div>
      {actions}
    </div>
  )
}
