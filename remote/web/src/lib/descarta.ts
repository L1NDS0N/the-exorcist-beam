/**
 * Descarta! — baralho próprio desenhado em SVG (sem imagens). Carta = naipe + símbolo:
 * "s7", "oP" (Pula), "fI" (Inverte), "rD" (+2), "*W" (Coringa), "*Q" (Coringa +4).
 * Cada naipe tem cor E forma, para quem não distingue cores.
 */
export type Suit = 's' | 'o' | 'f' | 'r'
export const SUITS: Suit[] = ['s', 'o', 'f', 'r']

export const suitInfo: Record<Suit, { name: string; color: string; path: string }> = {
  // Sol: círculo com raios
  s: { name: 'Sol', color: '#e8890c', path: 'M12 6a6 6 0 1 0 0.01 0ZM12 0v3M12 21v3M0 12h3M21 12h3M3.5 3.5l2 2M18.5 18.5l2 2M3.5 20.5l2-2M18.5 5.5l2-2' },
  // Onda: duas ondas
  o: { name: 'Onda', color: '#1f7fd6', path: 'M1 9c3-4 6-4 9 0s6 4 9 0 4-2 4-2M1 16c3-4 6-4 9 0s6 4 9 0 4-2 4-2' },
  // Folha
  f: { name: 'Folha', color: '#2e9b4a', path: 'M3 21C3 9 11 3 21 3c0 10-6 18-18 18ZM3 21 15 9' },
  // Raio
  r: { name: 'Raio', color: '#8a3fd1', path: 'M14 1 4 14h7l-2 9 10-13h-7l2-9Z' },
}

export type CardFace = { suit?: Suit; wild: boolean; rank: string; label: string; name: string; color: string; points: number }

const actionLabel: Record<string, string> = { P: '⦸', I: '⇄', D: '+2', W: '✦', Q: '+4' }
const actionName: Record<string, string> = { P: 'Pula', I: 'Inverte', D: '+2', W: 'Coringa', Q: 'Coringa +4' }

/** Decompõe a carta para desenhar e para ler em voz alta (aria-label). */
export function face(c: string): CardFace {
  const s = c.slice(0, 1)
  const rank = c.slice(1)
  const wild = s === '*'
  const suit = wild ? undefined : (s as Suit)
  const num = /^[0-9]$/.test(rank)
  const sn = suit ? suitInfo[suit]?.name ?? '' : ''
  return {
    suit, wild, rank,
    label: num ? rank : actionLabel[rank] ?? '?',
    name: wild ? actionName[rank] ?? 'Coringa' : `${num ? rank : actionName[rank] ?? '?'} de ${sn}`,
    color: suit ? suitInfo[suit]?.color ?? '#555' : '#222',
    points: num ? Number(rank) : wild ? 50 : 20,
  }
}

/** Nome curto do naipe valendo (o coringa muda). */
export const suitName = (s: string) => suitInfo[s as Suit]?.name ?? ''
