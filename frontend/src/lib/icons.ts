/** Ícones do layout (16x16, traço na cor do texto). Vêm do protótipo Observatório. */
export const iconNames = ['ok', 'due', 'overdue', 'arrow', 'search', 'retry', 'info'] as const

export type IconName = (typeof iconNames)[number]
