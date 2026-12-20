/** Círculo do mapa, em porcentagem do lado do quadro. x e y são o canto, como no CSS. */
export type Bubble = { key: string; label: string; people: number; x: number; y: number; size: number }

type Item = { id: number; name: string; people: number }
type Circle = { x: number; y: number; r: number }

const maxBubbles = 8
/** Menor raio, em relação ao maior: o número precisa caber. */
const minShare = 0.3
const gap = 0.04
/** Com poucos departamentos, os círculos não enchem o quadro. */
const maxRadius = 0.62

export const othersKey = 'outros'

/**
 * Distribui os departamentos em círculos com área proporcional às pessoas. Departamentos vazios
 * ficam só na lista. Acima de oito, os menores se juntam em "Outros".
 */
export function bubblesOf(departments: ReadonlyArray<Item>): Bubble[] {
  const items = departments
    .filter(({ people }) => people > 0)
    .map(({ id, name, people }) => ({ key: String(id), label: name, people }))
    .toSorted((a, b) => b.people - a.people)
  if (items.length > maxBubbles) {
    const rest = items.splice(maxBubbles - 1)
    items.push({ key: othersKey, label: 'Outros', people: rest.reduce((total, { people }) => total + people, 0) })
  }
  const largest = Math.max(...items.map(({ people }) => people))
  const circles = pack(items.map(({ people }) => Math.max(minShare, Math.sqrt(people / largest))))

  // Centraliza e ajusta ao círculo de fora, com uma folga nas bordas.
  const middle = (low: number[], high: number[]) => (Math.min(...low) + Math.max(...high)) / 2
  const centerX = middle(circles.map(({ x, r }) => x - r), circles.map(({ x, r }) => x + r))
  const centerY = middle(circles.map(({ y, r }) => y - r), circles.map(({ y, r }) => y + r))
  const reach = Math.max(...circles.map(({ x, y, r }) => Math.hypot(x - centerX, y - centerY) + r))
  const scale = Math.min(0.94 / reach, maxRadius)

  return circles.map(({ x, y, r }, index) => ({
    ...items[index]!,
    x: 50 + (x - centerX - r) * scale * 50,
    y: 50 + (y - centerY - r) * scale * 50,
    size: r * scale * 100,
  }))
}

/** Coloca cada círculo encostado em outros dois, o mais perto possível do centro dos anteriores. */
function pack(radii: number[]): Circle[] {
  const placed: Circle[] = []
  for (const r of radii) {
    const [first, second] = placed
    if (!first) placed.push({ x: 0, y: 0, r })
    else if (!second) placed.push({ x: first.r + r + gap, y: 0, r })
    else placed.push(closest(placed, r))
  }
  return placed
}

function closest(placed: Circle[], r: number): Circle {
  const weight = placed.reduce((total, circle) => total + circle.r ** 2, 0)
  const centerX = placed.reduce((total, circle) => total + circle.x * circle.r ** 2, 0) / weight
  const centerY = placed.reduce((total, circle) => total + circle.y * circle.r ** 2, 0) / weight
  const distance = ({ x, y }: Circle) => Math.hypot(x - centerX, y - centerY)
  return placed
    .flatMap((a, index) => placed.slice(index + 1).flatMap((b) => touching(a, b, r)))
    .filter((option) =>
      placed.every((other) => Math.hypot(option.x - other.x, option.y - other.y) > r + other.r + gap - 1e-6),
    )
    .reduce((best, option) => (distance(option) < distance(best) ? option : best))
}

/** As duas posições de um círculo de raio r que encosta em a e em b. */
function touching(a: Circle, b: Circle, r: number): Circle[] {
  const toA = a.r + r + gap
  const toB = b.r + r + gap
  const distance = Math.hypot(b.x - a.x, b.y - a.y)
  if (distance > toA + toB) return []
  const along = (toA ** 2 - toB ** 2 + distance ** 2) / (2 * distance)
  const aside = Math.sqrt(Math.max(0, toA ** 2 - along ** 2))
  const unitX = (b.x - a.x) / distance
  const unitY = (b.y - a.y) / distance
  return [aside, -aside].map((side) => ({
    x: a.x + along * unitX - side * unitY,
    y: a.y + along * unitY + side * unitX,
    r,
  }))
}
