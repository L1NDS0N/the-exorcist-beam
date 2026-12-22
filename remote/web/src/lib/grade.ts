/** Regras da Grade Assombrada que o celular confere antes de mandar (o projetor confere de novo). */

const fold = (s: string) => s.normalize('NFD').replace(/\p{Mn}/gu, '').toLowerCase().replace(/[^\p{L}\p{N}]+/gu, ' ').trim()

/** Motivo para recusar a pista, ou '' se ela serve: uma palavra que não é nem contém palavra da grade. */
export function clueProblem(clue: string, grid: string[]): string {
  const c = clue.trim()
  if (!fold(c)) return 'Escreva uma palavra'
  if (/\s/.test(c) || /[^\p{L}\p{Mn}-]/u.test(c) || (c.match(/-/g) ?? []).length > 1) return 'A pista é uma palavra só, sem números nem espaços'
  const k = fold(c).replace(/ /g, '')
  for (const w of grid) {
    const parts = [...fold(w).split(' '), fold(w).replace(/ /g, '')].filter((x) => x.length >= 3)
    if (parts.some((x) => k === x || k.includes(x) || (k.length >= 4 && x.includes(k)) || prefix(k, x))) return 'A pista não pode ser nem conter uma palavra da grade'
  }
  return ''
}

/** Votos por casa (o -1, passar a vez, fica de fora). */
export function tally(votes?: Record<string, number>): Record<number, number> {
  const out: Record<number, number> = {}
  for (const v of Object.values(votes ?? {})) if (v >= 0) out[v] = (out[v] ?? 0) + 1
  return out
}

/** Mesma família (cachorro x cachorrada): começo comum longo, como no projetor. */
function prefix(a: string, b: string): boolean {
  let n = 0
  while (n < a.length && n < b.length && a[n] === b[n]) n++
  return n >= 4 && n * 3 > Math.min(a.length, b.length) * 2
}
