import type { ReactNode } from 'react'
import type { IconName } from '../lib/icons'

const line = {
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.6,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
} as const

const circle = <circle cx="8" cy="8" r="6.4" fill="none" stroke="currentColor" strokeWidth="1.5" />

const shapes: Record<IconName, ReactNode> = {
  ok: (
    <>
      {circle}
      <path d="M5.1 8.3l2 2 3.9-4.2" {...line} />
    </>
  ),
  due: (
    <>
      {circle}
      <path d="M8 4.6V8l2.4 1.6" {...line} />
    </>
  ),
  overdue: (
    <>
      <path d="M8 1.9l6.4 11.4H1.6z" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round" />
      <path d="M8 6.2v3.3" {...line} />
      <circle cx="8" cy="11.4" r=".9" fill="currentColor" />
    </>
  ),
  arrow: <path d="M3 8h10M9 4l4 4-4 4" {...line} />,
  search: (
    <>
      <circle cx="7" cy="7" r="4.6" fill="none" stroke="currentColor" strokeWidth="1.5" />
      <path d="M10.5 10.5L14 14" {...line} />
    </>
  ),
  retry: <path d="M13 8a5 5 0 1 1-1.6-3.7M13 2.5v3h-3" {...line} />,
  info: (
    <>
      {circle}
      <path d="M8 7.2v4" {...line} />
      <circle cx="8" cy="4.9" r=".9" fill="currentColor" />
    </>
  ),
}

type IconProps = {
  name: IconName
  className?: string
}

/** Ícone decorativo: o texto ao lado é que carrega o significado. */
export function Icon({ name, className = 'ico' }: IconProps) {
  return (
    <svg className={className} viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      {shapes[name]}
    </svg>
  )
}
