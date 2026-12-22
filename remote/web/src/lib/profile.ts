/** Perfil: API do projetor e fontes gratuitas de avatar (chamadas direto do navegador). */
import type { UserInfo } from './auth'

export type Person = { name: string; display?: string; picture?: string }

async function call<T>(method: string, url: string, body?: unknown): Promise<T> {
  const r = await fetch(url, { method, headers: body ? { 'Content-Type': 'application/json' } : undefined, body: body ? JSON.stringify(body) : undefined })
  if (!r.ok) throw new Error((await r.text()).trim() || `HTTP ${r.status}`)
  return (r.status === 204 ? undefined : await r.json()) as T
}

export const profileApi = {
  get: () => call<{ user: UserInfo; google: boolean }>('GET', '/api/me/profile'),
  save: (display: string, picture: string) => call<{ user: UserInfo; google: boolean }>('PUT', '/api/me/profile', { display, picture }),
  people: () => call<Person[]>('GET', '/api/people'),
  googleStart: () => call<{ id: string; code: string; url: string }>('POST', '/api/me/google/start'),
  googleStatus: (id: string) => call<{ status: string; message?: string }>('GET', `/api/me/google/${id}`),
  googleUnlink: () => call<void>('DELETE', '/api/me/google'),
}

/** Nome que aparece na tela: o de exibição, se houver. */
export const shown = (p: { name: string; display?: string } | undefined, fallback = '') => p?.display || p?.name || fallback

/** Mesma regra do servidor: só https, sem usuário/senha embutidos. "" = sem foto. */
export function photoError(url: string): string | null {
  const v = url.trim()
  if (!v) return null
  if (v.length > 1000) return 'Endereço longo demais'
  try {
    const u = new URL(v)
    if (u.protocol !== 'https:') return 'Use um endereço https://'
    if (u.username || u.password) return 'Endereço inválido'
    return null
  } catch { return 'Endereço inválido' }
}

/** DiceBear: gerador de avatar gratuito, sem chave (https://www.dicebear.com). */
export const diceStyles = ['adventurer', 'avataaars', 'bottts', 'fun-emoji', 'lorelei', 'micah', 'notionists', 'pixel-art', 'thumbs', 'shapes'] as const
export const dicebear = (style: string, seed: string) => `https://api.dicebear.com/9.x/${style}/svg?seed=${encodeURIComponent(seed)}`
export const randomSeeds = (n: number, rnd: () => number = Math.random) => Array.from({ length: n }, () => rnd().toString(36).slice(2, 10))

/**
 * GIF/WebP: nenhum provedor grande tem busca gratuita sem chave (Tenor foi desligado em 2026;
 * GIPHY e KLIPY exigem chave grátis). A chave do GIPHY é opcional e fica só neste navegador.
 */
const GKEY = 'hy300.giphyKey'
export const giphyKey = () => localStorage.getItem(GKEY) ?? ''
export const setGiphyKey = (k: string) => (k.trim() ? localStorage.setItem(GKEY, k.trim()) : localStorage.removeItem(GKEY))

type GiphyItem = { id: string; title: string; images: { fixed_width_small?: { url: string; webp?: string }; original?: { url: string; webp?: string } } }
export function giphyResults(data: { data?: GiphyItem[] }): { id: string; title: string; thumb: string; url: string }[] {
  return (data.data ?? []).flatMap((g) => {
    const o = g.images.original, t = g.images.fixed_width_small ?? o
    const url = o?.webp || o?.url
    return url && t ? [{ id: g.id, title: g.title, thumb: t.webp || t.url, url }] : []
  })
}
export async function searchGiphy(q: string, key = giphyKey()) {
  const r = await fetch(`https://api.giphy.com/v1/gifs/search?api_key=${encodeURIComponent(key)}&q=${encodeURIComponent(q)}&limit=12&rating=g`)
  if (!r.ok) throw new Error(r.status === 401 || r.status === 403 ? 'Chave do GIPHY inválida' : `GIPHY: HTTP ${r.status}`)
  return giphyResults(await r.json())
}
