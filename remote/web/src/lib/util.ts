/** Sem acento e em minúsculas, para comparar e buscar texto. */
export const fold = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()

/** Cópia embaralhada (Fisher-Yates); não mexe na lista original. */
export function shuffle<T>(list: readonly T[], rnd = Math.random): T[] {
  const a = [...list]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(rnd() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}
