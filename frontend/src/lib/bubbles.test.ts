import { describe, expect, it } from 'vitest'
import { bubblesOf } from './bubbles'

const departments = (...people: number[]) => people.map((count, id) => ({ id, name: `D${id}`, people: count }))

describe('mapa de bolhas', () => {
  it('deixa os departamentos vazios só na lista', () => {
    expect(bubblesOf([])).toEqual([])
    expect(bubblesOf(departments(0, 0))).toEqual([])
    expect(bubblesOf(departments(3, 0)).map(({ key }) => key)).toEqual(['0'])
  })

  it('desenha áreas proporcionais às pessoas', () => {
    const [large, small] = bubblesOf(departments(25, 100))
    expect(large!.people).toBe(100)
    expect((large!.size / small!.size) ** 2).toBeCloseTo(4)
  })

  it('junta os menores em "Outros" acima de oito', () => {
    expect(bubblesOf(departments(8, 7, 6, 5, 4, 3, 2, 1))).toHaveLength(8)
    const bubbles = bubblesOf(departments(9, 8, 7, 6, 5, 4, 3, 2, 1))
    expect(bubbles).toHaveLength(8)
    expect(bubbles.at(-1)).toMatchObject({ label: 'Outros', people: 3 })
  })

  it.each([
    [[1]],
    [[5, 5]],
    [[96, 66, 52, 34]],
    [[500, 1, 1, 1, 1, 1, 1, 1]],
    [[1, 1, 1, 1, 1, 1, 1, 1]],
    [[40, 30, 20, 10, 5, 3, 2, 200, 100, 90]],
  ])('não sobrepõe nem sai do quadro: %j', (people) => {
    const circles = bubblesOf(departments(...people)).map(({ x, y, size }) => ({
      x: x + size / 2,
      y: y + size / 2,
      r: size / 2,
    }))
    circles.forEach((a, index) => {
      expect(Math.hypot(a.x - 50, a.y - 50) + a.r).toBeLessThanOrEqual(50)
      for (const b of circles.slice(index + 1)) {
        expect(Math.hypot(a.x - b.x, a.y - b.y)).toBeGreaterThan(a.r + b.r)
      }
    })
  })
})
