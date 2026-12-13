import type { IconName } from './icons'
import { paths } from './paths'

/** Conta com a situação do acesso, como o backend devolve. */
export type Account = {
  id: number
  name: string
  email: string
  role: 'admin' | 'employee'
  isActive: boolean
  hasPassword: boolean
  /** Prazo do link pendente, ou null quando não há um. */
  linkExpiresAt: string | null
}

/**
 * Endereço que a pessoa abre para criar a senha. O token vai depois do #, parte que o
 * navegador não envia ao servidor: assim ele não aparece nos logs.
 */
export function passwordLinkUrl(origin: string, token: string): string {
  return `${origin}${paths.senha}#${token}`
}

export function tokenFromHash(hash: string): string {
  return hash.replace(/^#/, '')
}

type AccessView = {
  label: string
  icon: IconName
  className: string
}

/** Situação do acesso: cor, ícone e texto, sempre os três. */
export function accessView({ isActive, hasPassword, linkExpiresAt }: Account): AccessView {
  if (!isActive) return { label: 'Desativada', icon: 'info', className: 'muted' }
  if (linkExpiresAt) {
    return { label: hasPassword ? 'Redefinição pendente' : 'Convite pendente', icon: 'due', className: 'st-due' }
  }
  if (hasPassword) return { label: 'Com acesso', icon: 'ok', className: 'st-ok' }
  return { label: 'Sem acesso', icon: 'info', className: 'muted' }
}

/** Texto do botão que gera o link. */
export function linkActionLabel({ hasPassword, linkExpiresAt }: Account): string {
  if (hasPassword) return linkExpiresAt ? 'Gerar novo link' : 'Redefinir senha'
  return linkExpiresAt ? 'Gerar novo convite' : 'Gerar convite'
}

/** Busca por nome ou e-mail, sem diferenciar maiúsculas nem acentos. */
export function searchAccounts(accounts: ReadonlyArray<Account>, query: string): Account[] {
  const wanted = normalize(query.trim())
  return accounts.filter((account) => normalize(`${account.name} ${account.email}`).includes(wanted))
}

function normalize(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}

export function formatDeadline(iso: string): string {
  return new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}
