import { useId, type ReactNode } from 'react'
import { cx } from '../lib/classes'
import { Icon } from './Icon'

/** Atributos que ligam o campo ao rótulo, à ajuda e ao erro. */
export type FieldControlProps = {
  id: string
  'aria-invalid': boolean | undefined
  'aria-describedby': string | undefined
}

type FieldProps = {
  label: string
  help?: string
  error?: string
  children: (control: FieldControlProps) => ReactNode
}

/** Rótulo sempre visível, ajuda opcional e erro junto ao campo. */
export function Field({ label, help, error, children }: FieldProps) {
  const id = useId()
  const helpId = `${id}-help`
  const errorId = `${id}-error`
  const describedBy = cx(help && helpId, error && errorId) || undefined

  return (
    <div className={cx('field', error && 'invalid')}>
      <label htmlFor={id}>{label}</label>
      {children({ id, 'aria-invalid': error ? true : undefined, 'aria-describedby': describedBy })}
      {help && (
        <span className="help" id={helpId}>
          {help}
        </span>
      )}
      {error && (
        <span className="err" id={errorId}>
          <Icon name="overdue" />
          {error}
        </span>
      )}
    </div>
  )
}
