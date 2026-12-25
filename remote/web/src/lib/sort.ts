/** Cópia da lista com o item de `from` levado para `to`; posição fora da lista não muda nada. */
export function moveTo<T>(list: T[], from: number, to: number): T[] {
  if (from < 0 || to < 0 || from >= list.length || to >= list.length || from === to) return list
  const out = [...list]
  out.splice(to, 0, ...out.splice(from, 1))
  return out
}

/** Onde a linha arrastada cai: `mids` são os centros das linhas antes de arrastar, `y` o centro dela agora. */
export const dropIndex = (mids: number[], from: number, y: number) => mids.filter((m, i) => i !== from && m < y).length
