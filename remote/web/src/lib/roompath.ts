/** Endereço da sala, sem puxar o resto da lib dos jogos para o pacote principal. */

/** "/sala/kxpt" -> "KXPT"; outras páginas -> null. */
export function roomInPath(path: string): string | null {
  const m = path.match(/^\/sala(?:\/([^/]*))?\/?$/)
  return m ? cleanCode(m[1] ?? '') : null
}

export const cleanCode = (v: string) => v.toUpperCase().replace(/[^A-Z]/g, '').slice(0, 4)
