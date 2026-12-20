/** Procura um trecho no texto, sem diferenciar maiúsculas nem acentos. */
export function matchesText(text: string, query: string): boolean {
  return normalize(text).includes(normalize(query.trim()))
}

function normalize(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}

/** "1 time" ou "3 times". */
export function plural(count: number, one: string, many: string): string {
  return `${count} ${count === 1 ? one : many}`
}
