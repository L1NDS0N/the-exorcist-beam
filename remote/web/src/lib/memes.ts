/**
 * memegen.link (código aberto, MIT, sem chave): modelos clássicos de meme com texto.
 * Serve WebP (inclusive animado) com CORS aberto; o projetor guarda só a URL.
 */
export const MEMEGEN_CREDIT = 'Memes: memegen.link, código aberto (MIT), modelos de terceiros'
export const MEMEGEN_LICENSE = 'https://github.com/jacebrowning/memegen'
const API = 'https://api.memegen.link'

export type Meme = { id: string; name: string; animated: boolean; keywords: string[] }

export async function fetchMemes(): Promise<Meme[]> {
  const r = await fetch(`${API}/templates`)
  if (!r.ok) throw new Error('memegen.link fora do ar')
  const list = (await r.json()) as { id: string; name: string; styles?: string[]; keywords?: string[] }[]
  return list.map((t) => ({ id: t.id, name: t.name, animated: !!t.styles?.includes('animated'), keywords: t.keywords ?? [] }))
}

/** Escapes do memegen: espaço vira "_", e os caracteres reservados viram códigos. */
export function memeText(s: string): string {
  const t = s.trim()
  if (!t) return '_'
  return t.replace(/_/g, '__').replace(/-/g, '--').replace(/ /g, '_').replace(/\?/g, '~q').replace(/&/g, '~a')
    .replace(/%/g, '~p').replace(/#/g, '~h').replace(/\//g, '~s').replace(/\\/g, '~b').replace(/</g, '~l').replace(/>/g, '~g').replace(/"/g, "''")
}

export const memeUrl = (id: string, top = '', bottom = '', width?: number) =>
  `${API}/images/${encodeURIComponent(id)}${top || bottom ? `/${encodeURIComponent(memeText(top))}/${encodeURIComponent(memeText(bottom))}` : ''}.webp${width ? `?width=${width}` : ''}`

const fold = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
export const findMemes = (list: Meme[], q: string) => {
  const t = fold(q.trim())
  return t ? list.filter((m) => fold(`${m.id} ${m.name} ${m.keywords.join(' ')}`).includes(t)) : list
}
