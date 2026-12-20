import { describe, expect, it } from 'vitest'
import {
  choosePosition,
  fieldOf,
  moneyField,
  parseMoney,
  summaryText,
  trackOf,
  variationText,
  type Position,
} from './organization'

const dev: Position = { title: 'Desenvolvedor', levels: [{ level: 'senior', people: 2 }, { level: 'junior', people: 1 }] }
const designer: Position = { title: 'Designer', levels: [{ level: 'pleno', people: 2 }] }

describe('organização', () => {
  it('resume a estrutura', () => {
    const team = { id: 1, name: 'Dados', people: 1, ledByMe: false }
    expect(summaryText({ departments: [{ id: 1, name: 'A', people: 1, teams: [team] }], people: 1 })).toBe(
      '1 departamento · 1 time · 1 pessoa',
    )
    expect(summaryText({ departments: [], people: 0 })).toBe('0 departamentos · 0 times · 0 pessoas')
  })

  it('mostra os quatro níveis na ordem da carreira', () => {
    expect(trackOf(dev).map(({ level, found }) => [level, found?.people])).toEqual([
      ['junior', 1],
      ['pleno', undefined],
      ['senior', 2],
      ['specialist', undefined],
    ])
  })

  it('escolhe o cargo pelo nome ou pelo tamanho', () => {
    expect(choosePosition([designer, dev], '')).toBe(dev)
    expect(choosePosition([designer, dev], '  DESIGNER ')).toBe(designer)
    expect(choosePosition([designer, dev], 'Excluído')).toBe(dev)
    expect(choosePosition([], '')).toBeUndefined()
  })

  it('lê valores em reais', () => {
    expect(['5.200,00', '5200', 'R$ 5200,5', '1.234.567,89', '0,07'].map(parseMoney)).toEqual([
      520000, 520000, 520050, 123456789, 7,
    ])
    // Ponto com duas casas pode ser decimal de outro país: melhor perguntar.
    expect(['', 'abc', '5200.50', '5.20', '1,234', '-5', '5.2000'].map(parseMoney)).toEqual(Array(7).fill(null))
    expect(parseMoney(moneyField(1234567))).toBe(1234567)
  })

  it('descreve a variação', () => {
    expect(variationText(100000, 110000)).toBe('aumento de 10%')
    expect(variationText(980000, 945000)).toBe('redução de 3,6%')
    expect(variationText(980000, 980001)).toBe('aumento de menos de 0,1%')
    expect(variationText(0, 100)).toMatch(/^aumento de R\$/)
  })

  it('liga o erro do backend ao campo', () => {
    expect(fieldOf('name_taken')).toBe('name')
    expect(fieldOf('stale')).toBeUndefined()
  })
})
