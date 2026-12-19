import { describe, expect, it } from 'vitest'
import { levelBars, readyRuleText, scopeText, summaryText, type Dashboard } from './dashboard'

const base: Dashboard = {
  today: '2026-12-18',
  totals: { overdue: 0, dueSoon: 0, ok: 0, active: 0 },
  departments: 4,
  teamsLed: 0,
  levels: {},
  upcoming: [],
  ready: [],
  readyRule: { minAverage: 4.5, minReviews: 2, minMonths: 12 },
}

describe('painel', () => {
  it('resume os prazos', () => {
    expect(summaryText({ ...base.totals, overdue: 1, dueSoon: 3 })).toBe(
      '1 feedback atrasado e 3 vencendo nos próximos 30 dias.',
    )
    expect(summaryText({ ...base.totals, overdue: 12 })).toMatch(/^12 feedbacks atrasados e nenhum vencendo/)
    expect(summaryText({ ...base.totals, dueSoon: 2 })).toMatch(/^Nenhum feedback atrasado e 2 vencendo/)
    expect(summaryText(base.totals)).toMatch(/atrasado nem vencendo/)
  })

  it('diz de onde são as pessoas', () => {
    expect(scopeText(base, true)).toBe('Em 4 departamentos')
    expect(scopeText({ ...base, departments: 1 }, true)).toBe('Em 1 departamento')
    expect(scopeText({ ...base, teamsLed: 1 }, false)).toBe('No seu time')
    expect(scopeText({ ...base, teamsLed: 2 }, false)).toBe('Nos seus 2 times')
  })

  it('explica o critério com os números do backend', () => {
    expect(readyRuleText(base.readyRule)).toBe(
      'Média de 4,5 ou mais em pelo menos 2 feedbacks e 12 meses ou mais no nível atual',
    )
  })

  it('mostra os quatro níveis, mesmo vazios', () => {
    expect(levelBars({ senior: 1, junior: 4 }).map(({ label, count, share }) => [label, count, share])).toEqual([
      ['Júnior', 4, 1],
      ['Pleno', 0, 0],
      ['Sênior', 1, 0.25],
      ['Especialista', 0, 0],
    ])
    expect(levelBars({}).every(({ share }) => share === 0)).toBe(true)
  })
})
