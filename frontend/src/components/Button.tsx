import type { ButtonHTMLAttributes } from 'react'
import { buttonClass, cx, type ButtonSize, type ButtonVariant } from '../lib/classes'

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: ButtonVariant
  size?: ButtonSize
}

export function Button({ variant, size, className, type = 'button', ...rest }: ButtonProps) {
  return <button type={type} className={cx(buttonClass(variant, size), className)} {...rest} />
}
