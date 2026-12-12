/** Junta nomes de classe, ignorando os vazios. */
export function cx(...names: Array<string | false | null | undefined>): string {
  return names.filter(Boolean).join(' ')
}

export type ButtonVariant = 'solid' | 'ghost'
export type ButtonSize = 'md' | 'sm'

/** Classes do botão, para usar também em links com cara de botão. */
export function buttonClass(variant: ButtonVariant = 'solid', size: ButtonSize = 'md'): string {
  return cx('btn', variant === 'ghost' && 'ghost', size === 'sm' && 'sm')
}
