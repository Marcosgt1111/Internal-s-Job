import { cx } from '../lib/classes'

type SkeletonProps = {
  /** Largura em CSS, por exemplo "60%" ou "90px". */
  width: string
  shape?: 'line' | 'thin' | 'pill'
}

/** Marcador de carregamento. Quem envolve deve usar aria-busy e um nome. */
export function Skeleton({ width, shape = 'line' }: SkeletonProps) {
  return <div className={cx('skel', shape !== 'line' && shape)} style={{ width }} />
}
