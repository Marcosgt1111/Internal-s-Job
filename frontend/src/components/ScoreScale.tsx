import { useId } from 'react'
import { cx } from '../lib/classes'
import { Icon } from './Icon'

const options = [
  { value: 1, hint: 'Abaixo' },
  { value: 2, hint: 'Parcial' },
  { value: 3, hint: 'Atende' },
  { value: 4, hint: 'Supera' },
  { value: 5, hint: 'Excepcional' },
] as const

export type Score = (typeof options)[number]['value']

type ScoreScaleProps = {
  legend: string
  name: string
  value: Score | null
  onChange: (value: Score) => void
  help?: string
  error?: string
}

/** Nota de 1 a 5 (inteira, como no banco). */
export function ScoreScale({ legend, name, value, onChange, help, error }: ScoreScaleProps) {
  const id = useId()
  const helpId = `${id}-help`
  const errorId = `${id}-error`

  return (
    <fieldset
      className={cx('field', error && 'invalid')}
      aria-describedby={cx(help && helpId, error && errorId) || undefined}
    >
      <legend>{legend}</legend>
      <div className="scale">
        {options.map((option) => (
          <label key={option.value}>
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={value === option.value}
              onChange={() => onChange(option.value)}
            />
            <b>{option.value}</b>
            <span>{option.hint}</span>
          </label>
        ))}
      </div>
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
    </fieldset>
  )
}
