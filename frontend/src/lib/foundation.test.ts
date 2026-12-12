import { describe, expect, it } from 'vitest'
import { buttonClass, cx } from './classes'
import { statusView } from './feedbackStatus'
import { iconNames } from './icons'
import { initials } from './initials'
import { levelLabel, levels } from './level'

describe('statusView', () => {
  it('traduz os três status do backend', () => {
    expect(statusView('ok').label).toBe('Em dia')
    expect(statusView('due_soon').label).toBe('Vence em breve')
    expect(statusView('overdue').label).toBe('Atrasado')
  })

  it('dá ícone e cor próprios a cada status', () => {
    const all = (['ok', 'due_soon', 'overdue'] as const).map(statusView)
    expect(new Set(all.map((view) => view.icon)).size).toBe(3)
    expect(new Set(all.map((view) => view.className)).size).toBe(3)
    all.forEach((view) => expect(iconNames).toContain(view.icon))
  })
})

describe('levelLabel', () => {
  it('nomeia os quatro níveis em português', () => {
    expect(levels.map(levelLabel)).toEqual(['Júnior', 'Pleno', 'Sênior', 'Especialista'])
  })
})

describe('initials', () => {
  it('usa o primeiro e o último nome', () => {
    expect(initials('Ana Ribeiro')).toBe('AR')
    expect(initials('  maria da silva  ')).toBe('MS')
  })

  it('aceita um nome só e nome vazio', () => {
    expect(initials('Bruno')).toBe('B')
    expect(initials('   ')).toBe('?')
  })
})

describe('classes', () => {
  it('ignora valores vazios', () => {
    expect(cx('a', false, undefined, 'b')).toBe('a b')
  })

  it('monta as variações do botão', () => {
    expect(buttonClass()).toBe('btn')
    expect(buttonClass('ghost', 'sm')).toBe('btn ghost sm')
  })
})
