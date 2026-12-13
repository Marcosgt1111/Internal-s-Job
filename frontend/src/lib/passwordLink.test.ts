import { describe, expect, it } from 'vitest'
import { accessView, linkActionLabel, passwordLinkUrl, searchAccounts, tokenFromHash, type Account } from './passwordLink'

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
  it('leva o token só depois do #, fora do que vai ao servidor', () => {
    const url = new URL(passwordLinkUrl('http://localhost:5173', 'ABC234'))
    expect(url.pathname + url.search).toBe('/senha')
    expect(tokenFromHash(url.hash)).toBe('ABC234')
    expect(tokenFromHash('')).toBe('')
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
