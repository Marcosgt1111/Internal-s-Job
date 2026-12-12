/** Nível do cargo, como o backend devolve. */
export type Level = 'junior' | 'pleno' | 'senior' | 'specialist'

const labels: Record<Level, string> = {
  junior: 'Júnior',
  pleno: 'Pleno',
  senior: 'Sênior',
  specialist: 'Especialista',
}

export const levels = Object.keys(labels) as Level[]

export function levelLabel(level: Level): string {
  return labels[level]
}
