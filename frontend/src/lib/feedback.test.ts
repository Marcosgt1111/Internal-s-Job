import { describe, expect, it } from 'vitest'
import {
  counterText,
  dueSentence,
  feedbackErrors,
  initialFeedback,
  isChanged,
  nextFeedbackText,
  type FeedbackForm,
} from './feedback'

const dates = { minDate: '2026-06-13', maxDate: '2026-12-13' }
const filled: FeedbackForm = { date: '2026-12-13', score: 4, deliveries: 'Migração', strengths: '', improvements: '' }

describe('formulário de feedback', () => {
  it('começa na data de hoje, sem nota', () => {
    expect(initialFeedback(dates)).toMatchObject({ date: '2026-12-13', score: null })
  })

  it('na correção, começa com o que foi salvo', () => {
    const review = { ...filled, id: 1, score: 4, reviewer: 'Helena', editWindow: dates }
    expect(initialFeedback(dates, review)).toEqual(filled)
  })

  it('percebe texto não salvo', () => {
    expect(isChanged(filled, { ...filled })).toBe(false)
    expect(isChanged({ ...filled, strengths: 'Autonomia' }, filled)).toBe(true)
  })

  it('aponta o que falta: os pontos fortes e a desenvolver são opcionais', () => {
    expect(feedbackErrors(filled)).toEqual({})
    const empty = { ...initialFeedback(dates), date: '', deliveries: ' \n ' }
    expect(Object.keys(feedbackErrors(empty))).toEqual(['date', 'score', 'deliveries'])
  })

  it('limita os textos contando como o backend', () => {
    expect(feedbackErrors({ ...filled, strengths: ` ${'🚀'.repeat(4000)}\n` })).toEqual({})
    expect(feedbackErrors({ ...filled, strengths: 'a'.repeat(4012) }).strengths).toContain('12 a mais')
  })

  it('só mostra o contador perto do limite', () => {
    expect(counterText('a'.repeat(3499))).toBeUndefined()
    expect(counterText('a'.repeat(3612))).toBe('3.612 de 4.000 caracteres')
  })
})

describe('textos do prazo', () => {
  it('descreve o ciclo atual', () => {
    const due = { dueDate: '2026-12-24', status: 'due_soon' as const }
    expect(dueSentence({ ...due, daysUntilDue: 11 })).toBe('O prazo deste ciclo vence em 24 de dezembro de 2026.')
    expect(dueSentence({ ...due, daysUntilDue: -1 })).toContain('venceu em')
    expect(dueSentence({ ...due, daysUntilDue: 0 })).toContain('vence hoje')
  })

  it('não promete um alerta futuro quando ele já está valendo', () => {
    expect(nextFeedbackText({ dueDate: '2027-06-13', status: 'ok', daysUntilDue: 182 })).toBe(
      'O próximo fica para 13 de junho de 2027. O alerta aparece 30 dias antes.',
    )
    expect(nextFeedbackText({ dueDate: '2026-12-20', status: 'due_soon', daysUntilDue: 7 })).toContain('já está ativo')
  })
})
