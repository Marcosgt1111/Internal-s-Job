import type { ReactNode } from 'react'

type PageHeaderProps = {
  eyebrow?: string
  title: string
  sub?: string
  actions?: ReactNode
}

export function PageHeader({ eyebrow, title, sub, actions }: PageHeaderProps) {
  return (
    <div className="head">
      <div>
        {eyebrow && <p className="eyebrow">{eyebrow}</p>}
        <h1>{title}</h1>
        {sub && <p className="sub">{sub}</p>}
      </div>
      {actions}
    </div>
  )
}
