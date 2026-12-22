/**
 * Mais fontes de reação sem chave de API, com CORS aberto (o projetor guarda só a URL):
 * - Imgflip: os 100 modelos de meme mais usados (JPG/PNG).
 * - Wikimedia Commons: busca de GIFs animados livres (miniatura continua animada).
 */
export type Pic = { id: string; name: string; still: string; anim: string; full: string }

export const IMGFLIP_CREDIT = 'Memes: Imgflip (modelos populares, sem chave)'
export const IMGFLIP_URL = 'https://imgflip.com/api'
export async function fetchImgflip(): Promise<Pic[]> {
  const r = await fetch('https://api.imgflip.com/get_memes')
  if (!r.ok) throw new Error('Imgflip fora do ar')
  const j = (await r.json()) as { data?: { memes?: { id: string; name: string; url: string }[] } }
  return (j.data?.memes ?? []).map((m) => ({ id: m.id, name: m.name, still: m.url, anim: m.url, full: m.url }))
}

export const COMMONS_CREDIT = 'GIFs: Wikimedia Commons, licenças livres (veja cada arquivo)'
export const COMMONS_URL = 'https://commons.wikimedia.org/wiki/Category:Animated_GIF_files'
export async function fetchCommonsGifs(q: string): Promise<Pic[]> {
  const term = q.trim() || 'funny'
  const u = 'https://commons.wikimedia.org/w/api.php?action=query&format=json&origin=*&generator=search&gsrnamespace=6&gsrlimit=40' +
    `&gsrsearch=${encodeURIComponent(`filemime:image/gif ${term}`)}&prop=imageinfo&iiprop=url&iiurlwidth=160`
  const r = await fetch(u)
  if (!r.ok) throw new Error('Wikimedia fora do ar')
  const j = (await r.json()) as { error?: { info: string }; query?: { pages?: Record<string, { pageid: number; title: string; imageinfo?: { url: string; thumburl?: string }[] }> } }
  if (j.error) throw new Error('A busca da Wikimedia está ocupada, tente de novo')
  return Object.values(j.query?.pages ?? {}).flatMap((p) => {
    const i = p.imageinfo?.[0]
    if (!i) return []
    const thumb = i.thumburl ?? i.url
    return [{ id: String(p.pageid), name: p.title.replace(/^File:|\.gif$/gi, ''), still: thumb, anim: thumb, full: i.url }]
  })
}
