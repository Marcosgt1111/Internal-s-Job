import type { ReactNode, Ref } from 'react'

type PageHeaderProps = {
  eyebrow?: ReactNode
  title: string
  /** Para a tela levar o foco ao título. */
  titleRef?: Ref<HTMLHeadingElement>
  sub?: string
  /** Avatar ao lado do título. */
  avatar?: ReactNode
  actions?: ReactNode
}

export function PageHeader({ eyebrow, title, titleRef, sub, avatar, actions }: PageHeaderProps) {
  return (
    <div className="head">
      <div className={avatar ? 'person' : undefined}>
        {avatar}
        <div>
          {eyebrow && <p className="eyebrow">{eyebrow}</p>}
          <h1 ref={titleRef} tabIndex={titleRef ? -1 : undefined}>
            {title}
          </h1>
          {sub && <p className="sub">{sub}</p>}
        </div>
      </div>
      {actions}
    </div>
  )
}
