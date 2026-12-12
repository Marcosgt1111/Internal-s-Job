import { cx } from '../lib/classes'
import { initials } from '../lib/initials'

type AvatarProps = {
  name: string
  size?: 'sm' | 'md' | 'lg'
  /** Informe quando o nome não aparece escrito ao lado do avatar. */
  label?: string
}

export function Avatar({ name, size = 'md', label }: AvatarProps) {
  const className = cx('av', size !== 'md' && size)
  if (label) {
    return (
      <span className={className} role="img" aria-label={label} title={label}>
        {initials(name)}
      </span>
    )
  }
  return (
    <span className={className} aria-hidden="true">
      {initials(name)}
    </span>
  )
}
