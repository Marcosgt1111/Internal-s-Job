import type { IconName } from './icons'
import { paths } from './paths'
import { matchesText } from './text'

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
  /** Times que ficam sem líder se a conta for desativada. */
  leadsTeams: string[]
}

/**
 * Confere o link de senha montado pelo servidor (APP_PUBLIC_URL), antes de mostrá-lo.
 * O endereço não vem desta aba: aberta por localhost, ela geraria um link que não abre nos
 * outros computadores. O token vai depois do #, parte que o navegador não envia ao servidor.
 * Devolve null se o link não tiver a forma esperada.
 */
export function checkedPasswordLink(url: string): string | null {
  try {
    const parsed = new URL(url)
    const ok =
      (parsed.protocol === 'https:' || parsed.protocol === 'http:') &&
      parsed.username === '' &&
      parsed.password === '' &&
      parsed.pathname === paths.senha &&
      parsed.search === '' &&
      tokenFromHash(parsed.hash) !== ''
    return ok ? parsed.href : null
  } catch {
    return null
  }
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
  return accounts.filter((account) => matchesText(`${account.name} ${account.email}`, query))
}

export function formatDeadline(iso: string): string {
  return new Date(iso).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
}
