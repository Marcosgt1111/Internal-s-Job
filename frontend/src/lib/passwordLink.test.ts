import { describe, expect, it } from 'vitest'
import { accessView, checkedPasswordLink, linkActionLabel, searchAccounts, tokenFromHash, type Account } from './passwordLink'

const account: Account = {
  id: 1,
  name: 'Íris Conceição',
  email: 'iris@empresa.example',
  role: 'employee',
  isActive: true,
  hasPassword: false,
  linkExpiresAt: null,
  leadsTeams: [],
}
const pending = { ...account, linkExpiresAt: '2026-12-15T12:00:00Z' }

describe('link de senha', () => {
  it('aceita o link do servidor, com o token só depois do #', () => {
    const url = new URL(checkedPasswordLink('https://192.168.0.50/senha#ABC234') ?? '')
    expect(url.pathname + url.search).toBe('/senha')
    expect(tokenFromHash(url.hash)).toBe('ABC234')
    expect(tokenFromHash('')).toBe('')
  })

  it.each([
    'javascript:alert(1)//senha#ABC',
    'https://192.168.0.50/outra#ABC',
    'https://192.168.0.50/senha?token=ABC',
    'https://192.168.0.50/senha#',
    'https://user:x@192.168.0.50/senha#ABC',
    'não é endereço',
  ])('recusa um link fora do formato: %s', (url) => {
    expect(checkedPasswordLink(url)).toBeNull()
  })
})

describe('situação do acesso', () => {
  it.each([
    [account, 'Sem acesso', 'Gerar convite'],
    [pending, 'Convite pendente', 'Gerar novo convite'],
    [{ ...account, hasPassword: true }, 'Com acesso', 'Redefinir senha'],
    [{ ...pending, hasPassword: true }, 'Redefinição pendente', 'Gerar novo link'],
  ])('mostra a situação e a ação certas', (value, label, action) => {
    expect(accessView(value).label).toBe(label)
    expect(linkActionLabel(value)).toBe(action)
  })

  it('conta desativada prevalece sobre o resto', () => {
    expect(accessView({ ...pending, isActive: false }).label).toBe('Desativada')
  })
})

describe('busca', () => {
  it('ignora acentos e maiúsculas e procura no e-mail', () => {
    expect(searchAccounts([account], ' IRIS conceicao ')).toHaveLength(1)
    expect(searchAccounts([account], 'empresa.example')).toHaveLength(1)
    expect(searchAccounts([account], '')).toHaveLength(1)
    expect(searchAccounts([account], 'bruno')).toHaveLength(0)
  })
})
