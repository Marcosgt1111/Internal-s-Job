import { describe, expect, it } from 'vitest'
import { healthMessage, toHealthState } from './health'

describe('toHealthState', () => {
  it('fica ok quando API e banco respondem', () => {
    expect(toHealthState({ status: 'ok', database: 'ok' })).toBe('ok')
  })

  it('indica erro quando o banco falha', () => {
    expect(toHealthState({ status: 'error', database: 'unavailable' })).toBe('error')
  })

  it('indica erro quando não há resposta', () => {
    expect(toHealthState(null)).toBe('error')
  })
})

describe('healthMessage', () => {
  it('descreve a falha de conexão', () => {
    expect(healthMessage('error')).toBe('Não foi possível conectar à API.')
  })
})
