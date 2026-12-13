import { describe, expect, it } from 'vitest'
import {
  dueText,
  emptyForm,
  filterEmployees,
  formatMoney,
  formatScore,
  longDate,
  missingFields,
  requestFrom,
  shortDate,
  shortMonth,
  type EmployeeSummary,
} from './employees'

const iris: EmployeeSummary = {
  id: 1,
  name: 'Íris Conceição',
  title: 'Analista de Dados',
  level: 'pleno',
  team: 'Dados',
  studyArea: 'Estatística',
  hireDate: '2022-10-03',
  isActive: true,
  averageScore: 4.3,
  canReview: true,
  nextFeedback: { dueDate: '2026-12-24', status: 'due_soon', daysUntilDue: 12 },
}
const people = [iris, { ...iris, id: 2, name: 'Bruno', level: 'junior' as const }, { ...iris, id: 3, isActive: false }]

describe('filtro de colaboradores', () => {
  it.each([
    [{ query: '', level: 'all' as const, isActive: true }, [1, 2]],
    [{ query: ' iris CONCEICAO', level: 'all' as const, isActive: true }, [1]],
    [{ query: 'estatistica', level: 'junior' as const, isActive: true }, [2]],
    [{ query: 'analista', level: 'senior' as const, isActive: true }, []],
    [{ query: '', level: 'all' as const, isActive: false }, [3]],
  ])('%o', (filters, ids) => {
    expect(filterEmployees(people, filters).map((person) => person.id)).toEqual(ids)
  })
})

describe('textos', () => {
  it('descreve o prazo', () => {
    expect([-14, -1, 0, 1, 18].map(dueText)).toEqual([
      'Venceu há 14 dias',
      'Venceu há 1 dia',
      'Vence hoje',
      'Em 1 dia',
      'Em 18 dias',
    ])
  })

  it('formata datas sem trocar o dia pelo fuso', () => {
    expect(shortMonth('2022-10-03')).toBe('out/2022')
    expect(shortDate('2026-12-24')).toBe('24/12/2026')
    expect(longDate('2026-01-01')).toBe('1 de janeiro de 2026')
  })

  it('formata nota e salário', () => {
    expect(formatScore(4)).toBe('4,0')
    expect(formatMoney(980000).replace(/\s/g, ' ')).toBe('R$ 9.800,00')
  })
})

describe('formulário', () => {
  it('aponta só os campos obrigatórios vazios', () => {
    expect(Object.keys(missingFields({ ...emptyForm, name: '  ' }))).toEqual(['name', 'email', 'hireDate', 'positionId'])
  })

  it('envia "sem time" como null e ids como número', () => {
    expect(requestFrom({ ...emptyForm, positionId: '7' })).toMatchObject({ teamId: null, positionId: 7 })
    expect(requestFrom({ ...emptyForm, positionId: '7', teamId: '3' })).toMatchObject({ teamId: 3 })
  })
})
