import { describe, expect, it } from 'vitest'
import { pendingText, type CareerStep, type Review } from './employees'
import { agreementText, firstName, previousPositions, trackOf } from './me'

const step = (title: string, level: CareerStep['level'], since: string, until: string | null): CareerStep => ({
  title,
  level,
  since,
  until,
  justification: '',
})
const review: Review = {
  id: 1,
  date: '2026-06-24',
  score: 4,
  reviewer: 'Helena Prado',
  deliveries: 'x',
  strengths: '',
  improvements: 'Comunicação',
  editWindow: null,
}
const pending = { date: '2026-12-18', visibleFrom: '2026-12-19T15:42:10.123-03:00' }

describe('trilha', () => {
  it('mostra os níveis percorridos no mesmo cargo', () => {
    const career = [step('Dev', 'pleno', '2025-01-06', null), step('Dev', 'junior', '2023-03-06', '2025-01-05')]
    const person = { title: 'Dev', level: 'pleno' as const, career }
    expect(trackOf(person).map(({ state, text }) => [state, text])).toEqual([
      ['done', 'mar/2023 a jan/2025'],
      ['now', 'Desde jan/2025'],
      ['ahead', 'Próximo passo'],
      ['other', ''],
    ])
    expect(previousPositions(person)).toEqual([])
  })

  it('não dá por percorrido o nível de outro cargo', () => {
    const before = step('Suporte', 'junior', '2022-10-03', '2024-10-06')
    const career = [step('Dados', 'pleno', '2024-10-07', null), before]
    const person = { title: 'Dados', level: 'pleno' as const, career }
    expect(trackOf(person).map(({ state }) => state)).toEqual(['other', 'now', 'ahead', 'other'])
    expect(previousPositions(person)).toEqual([before])
  })

  it('termina no especialista', () => {
    const career = [step('Dev', 'specialist', '2020-01-01', null)]
    const states = trackOf({ title: 'Dev', level: 'specialist', career }).map(({ state }) => state)
    expect(states).toEqual(['other', 'other', 'other', 'now'])
  })
})

describe('combinado', () => {
  it.each([
    [{ reviews: [], pendingReviews: [] }, /depois da primeira conversa/, undefined],
    [{ reviews: [], pendingReviews: [pending] }, /quando o feedback for liberado/, undefined],
    [{ reviews: [review], pendingReviews: [] }, /da última conversa:/, 'Comunicação'],
    [{ reviews: [review], pendingReviews: [pending] }, /da conversa de 24\/06\/2026:/, 'Comunicação'],
    [{ reviews: [{ ...review, improvements: '' }], pendingReviews: [] }, /não registrou/, undefined],
  ])('%#', (person, label, text) => {
    const agreement = agreementText(person)
    expect(agreement.label).toMatch(label)
    expect(agreement.text).toBe(text)
  })
})

it('usa a hora do sistema, e não a do navegador', () => {
  expect(pendingText(pending)).toBe('aparece aqui a partir de 19/12 às 15h42')
})

it('cumprimenta pelo primeiro nome', () => {
  expect(firstName(' Ana  Ribeiro ')).toBe('Ana')
})
