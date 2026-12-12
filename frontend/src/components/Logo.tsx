import logoUrl from '../assets/logo.svg'
import { cx } from '../lib/classes'

type LogoProps = {
  size?: 'md' | 'xl'
  /** Deixe vazio quando o link em volta já tem nome acessível. */
  alt?: string
}

export function Logo({ size = 'md', alt = '' }: LogoProps) {
  return <img className={cx('logo', size === 'xl' && 'logo-xl')} src={logoUrl} alt={alt} />
}
