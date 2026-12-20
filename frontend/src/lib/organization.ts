import { formatMoney, peopleCount } from './employees'
import { levels, type Level } from './level'
import { plural } from './text'

/** Os campos "admin" e "updatedAt" só vêm do backend para administradores. */
export type Team = {
  id: number
  name: string
  people: number
  ledByMe: boolean
  admin?: { leader: { id: number; name: string } | null; updatedAt: string }
}

export type Department = {
  id: number
  name: string
  people: number
  teams: Team[]
  updatedAt?: string
}

export type PositionLevel = {
  level: Level
  people: number
  admin?: { id: number; baseSalaryCents: number; updatedAt: string }
}

export type Position = {
  title: string
  /** Só os níveis cadastrados. */
  levels: PositionLevel[]
}

/** Estrutura da empresa. As contagens incluem só contas ativas. */
export type Organization = {
  people: number
  peopleWithoutTeam: number
  departments: Department[]
  positions: Position[]
}

/** Tipos de cadastro, com o endereço de cada um na API. */
export type Entity = 'departments' | 'teams' | 'positions'

export function summaryText({ departments, people }: Pick<Organization, 'departments' | 'people'>): string {
  const teams = departments.reduce((total, department) => total + department.teams.length, 0)
  return [
    plural(departments.length, 'departamento', 'departamentos'),
    plural(teams, 'time', 'times'),
    peopleCount(people),
  ].join(' · ')
}

/** Os quatro níveis, na ordem da carreira. Sem "found", o nível ainda não foi cadastrado. */
export function trackOf(position: Position) {
  return levels.map((level) => ({ level, found: position.levels.find((item) => item.level === level) }))
}

/** O cargo com o nome pedido, sem diferenciar maiúsculas nem espaços, ou o que tem mais gente. */
export function choosePosition(positions: Position[], title: string): Position | undefined {
  const key = (text: string) => text.trim().replace(/\s+/g, ' ').toLowerCase()
  const size = (position: Position) => position.levels.reduce((total, level) => total + level.people, 0)
  return (
    positions.find((position) => key(position.title) === key(title)) ??
    positions.toSorted((a, b) => size(b) - size(a)).at(0)
  )
}

/** Lê "5.200,00", "5200" ou "R$ 5200,5" em centavos. Null quando o texto deixa dúvida. */
export function parseMoney(text: string): number | null {
  const value = text.replace(/R\$|\s/g, '')
  if (!/^(\d{1,3}(\.\d{3})+|\d{1,9})(,\d{1,2})?$/.test(value)) return null
  const [whole = '', cents = ''] = value.replaceAll('.', '').split(',')
  return Number(whole) * 100 + Number(cents.padEnd(2, '0'))
}

/** Valor para o campo, sem o símbolo: "5.200,00". */
export function moneyField(cents: number): string {
  return (cents / 100).toLocaleString('pt-BR', { minimumFractionDigits: 2 })
}

/** "aumento de 10%" ou "redução de 3,5%". */
export function variationText(from: number, to: number): string {
  const direction = to > from ? 'aumento' : 'redução'
  if (from === 0) return `${direction} de ${formatMoney(to)}`
  const percent = (Math.abs(to - from) / from) * 100
  if (percent < 0.1) return `${direction} de menos de 0,1%`
  return `${direction} de ${percent.toLocaleString('pt-BR', { maximumFractionDigits: 1 })}%`
}

export type OrganizationField = 'name' | 'leader' | 'level' | 'salary'

const fieldByCode: Record<string, OrganizationField> = {
  invalid_name: 'name',
  name_taken: 'name',
  invalid_leader: 'leader',
  invalid_level: 'level',
  position_taken: 'level',
  invalid_salary: 'salary',
}

/** Campo a que o erro do backend se refere, se houver um. */
export function fieldOf(code: string): OrganizationField | undefined {
  return fieldByCode[code]
}
