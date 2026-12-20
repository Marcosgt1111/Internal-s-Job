import { describe, expect, it } from 'vitest'
import {
  differenceSentence,
  differenceText,
  durationText,
  initialPromotion,
  isBlank,
  kindNote,
  lateText,
  missingTexts,
  promotionErrors,
  promotionFieldOf,
  promotionRequest,
  todayISO,
  trendView,
  type PromotionEvaluation,
} from './promotion'

const rule = { minAverage: 4.5, minReviews: 2, minMonths: 12 }

describe('promoção', () => {
  it('mostra a diferença em reais e em porcentagem', () => {
    expect(differenceText(980000, 1540000)).toMatch(/^\+ R\$\s5\.600,00 \(\+57%\)$/)
    expect(differenceText(980000, 980000)).toBe('Mesma remuneração')
    expect(differenceText(0, 100000)).toMatch(/^\+ R\$\s1\.000,00$/)
    expect(differenceSentence(980000, 1540000)).toMatch(/^Aumento de R\$\s5\.600,00, 57%\.$/)
  })

  it('conta o tempo no cargo em anos e meses', () => {
    expect(durationText('2025-01-06', '2026-12-20')).toBe('1 ano e 11 meses')
    expect(durationText('2025-01-21', '2026-12-20')).toBe('1 ano e 10 meses')
    expect(durationText('2024-12-20', '2026-12-20')).toBe('2 anos')
    expect(durationText('2026-09-01', '2026-12-20')).toBe('3 meses')
    expect(durationText('2026-12-01', '2026-12-20')).toBe('menos de 1 mês')
  })

  it('formata o dia de hoje sem fuso', () => {
    expect(todayISO(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05')
  })

  it('recusa justificativa vazia, invisível ou longa', () => {
    const form = { positionId: '3', effectiveDate: '2026-12-20', justification: 'ok' }
    expect(promotionErrors(form)).toEqual({})
    expect(isBlank(' \u200b\n')).toBe(true)
    expect(promotionErrors({ ...form, justification: ' \u200b ' }).justification).toBe('A justificativa é obrigatória.')
    expect(promotionErrors({ ...form, justification: 'a'.repeat(4002) }).justification).toMatch(/Há 2 a mais/)
    expect(promotionErrors({ positionId: '', effectiveDate: '', justification: 'x' })).toEqual({
      positionId: 'Escolha o cargo proposto.',
      effectiveDate: 'Informe a data de vigência.',
    })
  })

  it('começa com a data de hoje e sem cargo', () => {
    expect(initialPromotion({ minDate: '2026-11-20', maxDate: '2026-12-20' })).toEqual({
      positionId: '',
      effectiveDate: '2026-12-20',
      justification: '',
    })
    expect(initialPromotion(null).effectiveDate).toBe('')
  })

  it('liga os erros do backend aos campos', () => {
    expect(promotionFieldOf('invalid_date')).toBe('effectiveDate')
    expect(promotionFieldOf('invalid_position')).toBe('positionId')
    expect(promotionFieldOf('stale')).toBeUndefined()
  })

  it('envia o que estava na tela para o backend perceber mudanças', () => {
    const evaluation = {
      current: { id: 1, updatedAt: 'a' },
      options: [{ id: 2, updatedAt: 'b' }],
    } as unknown as PromotionEvaluation
    const body = promotionRequest({ positionId: '2', effectiveDate: '2026-12-20', justification: 'x' }, evaluation)
    expect(body).toMatchObject({ positionId: 2, currentPositionId: 1, currentUpdatedAt: 'a', proposedUpdatedAt: 'b' })
  })

  it('explica a tendência e os atrasos', () => {
    expect(trendView({ kind: 'up', last: 5, previousAverage: 4 }).label).toBe('Subindo')
    expect(trendView({ kind: 'few', last: 4, previousAverage: null }).label).toBe('Poucos dados')
    expect(trendView({ kind: 'none', last: null, previousAverage: null }).detail).toBe('Nenhum feedback no nível atual')
    expect(lateText(0, 1)).toMatch(/Ainda não há intervalo/)
    expect(lateText(0, 3)).toBe('Nenhum atraso entre os feedbacks registrados')
    expect(lateText(2, 3)).toBe('2 intervalos passaram de 6 meses')
  })

  it('lista o que falta para estar pronta', () => {
    expect(missingTexts(['average', 'reviews'], rule, 0)).toEqual([
      'Ainda não tem feedback no nível atual.',
      'Menos de 2 feedbacks no nível atual.',
    ])
    expect(missingTexts(['average', 'months'], rule, 3)).toEqual([
      'Média abaixo de 4,5 no nível atual.',
      'Menos de 12 meses no nível atual.',
    ])
  })

  it('avisa quando a mudança foge do comum', () => {
    expect(kindNote('next')).toBeUndefined()
    expect(kindNote('skip')).toMatch(/pula um nível/)
    expect(kindNote('lateral')).toMatch(/mesmo nível/)
  })
})
