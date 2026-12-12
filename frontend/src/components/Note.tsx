import type { ReactNode } from 'react'
import { cx } from '../lib/classes'
import type { IconName } from '../lib/icons'
import { Icon } from './Icon'

type Tone = 'info' | 'ok' | 'bad'

const icons: Record<Tone, IconName> = { info: 'info', ok: 'ok', bad: 'overdue' }

type NoteProps = {
  tone?: Tone
  children: ReactNode
}

/** Aviso. O tom "bad" é anunciado na hora por leitores de tela. */
export function Note({ tone = 'info', children }: NoteProps) {
  return (
    <div className={cx('note', tone !== 'info' && tone)} role={tone === 'bad' ? 'alert' : 'status'}>
      <Icon name={icons[tone]} />
      <div>{children}</div>
    </div>
  )
}
