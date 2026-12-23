import { createSignal } from 'solid-js'
import { me } from './auth'

/** Item de mídia que o seletor compartilhado manda: imagem (emoji, meme, GIF) ou som. */
export type MediaKind = 'img' | 'sound'
export type MediaItem = { kind: MediaKind; url: string; label: string; still?: string; /** Do próprio aparelho: falta enviar (ownmedia.ts). */ file?: Blob }

export const MAX_FAVS = 200
export const MAX_RECENTS = 24

// Favoritos e recentes ficam só no navegador (localStorage), por usuário logado.
const favKey = (user: string) => `hy300.favs.${user}`
const recKey = (user: string) => `hy300.recents.${user}`

/** Aceita só https; o servidor valida de novo as URLs na hora de mostrar. */
export function validItem(x: unknown): x is MediaItem {
  if (!x || typeof x !== 'object') return false
  const it = x as MediaItem
  if (it.kind !== 'img' && it.kind !== 'sound') return false
  if (typeof it.url !== 'string' || typeof it.label !== 'string' || it.url.length > 1000) return false
  if (it.still !== undefined && (typeof it.still !== 'string' || !it.still.startsWith('https://'))) return false
  return it.url.startsWith('https://')
}

export function loadList(key: string, cap: number): MediaItem[] {
  try {
    const raw = JSON.parse(localStorage.getItem(key) ?? '[]')
    return Array.isArray(raw) ? raw.filter(validItem).slice(0, cap) : []
  } catch { return [] }
}

/** Liga/desliga um favorito; o mais novo fica no começo, limitado a MAX_FAVS. */
export function toggleIn(list: MediaItem[], it: MediaItem): MediaItem[] {
  if (list.some((f) => f.url === it.url)) return list.filter((f) => f.url !== it.url)
  return [it, ...list].slice(0, MAX_FAVS)
}

/** Põe o item no topo dos recentes, sem repetir. */
export function pushRecent(list: MediaItem[], it: MediaItem): MediaItem[] {
  return [it, ...list.filter((f) => f.url !== it.url)].slice(0, MAX_RECENTS)
}

const [tick, setTick] = createSignal(0)
const user = () => me()?.name ?? 'anon'
function cached(key: () => string, cap: number) {
  let last = '', val: MediaItem[] = []
  return () => {
    const id = `${tick()}|${key()}`
    if (id !== last) { last = id; val = loadList(key(), cap) }
    return val
  }
}
const favs = cached(() => favKey(user()), MAX_FAVS)
const recents = cached(() => recKey(user()), MAX_RECENTS)

function save(key: string, list: MediaItem[]) {
  try { localStorage.setItem(key, JSON.stringify(list)) } catch { /* cota cheia: ignora */ }
  setTick((n) => n + 1)
}

export const favorites = () => favs()
export const recentItems = () => recents()
export const isFav = (url: string) => favs().some((f) => f.url === url)
export const toggleFav = (it: MediaItem) => save(favKey(user()), toggleIn(favs(), it))
export const markUsed = (it: MediaItem) => save(recKey(user()), pushRecent(recents(), it))
