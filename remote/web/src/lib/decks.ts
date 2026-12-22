// Repertório estático dos jogos (#90): JSON versionados em data/decks/ do repositório,
// servidos pelo jsDelivr (CDN do GitHub, com CORS). Não vão no binário do agente nem
// no bundle do painel: o navegador do anfitrião busca na hora da partida, sorteia um
// pedaço e manda só ele ao agente (o segredo nunca passa pelos outros celulares).
//
// Cache: o índice traz o hash de cada baralho; o baralho fica no localStorage pela
// chave do hash. Índice em stale-while-revalidate (responde do cache e atualiza por
// trás). Sem rede e sem cache: lista vazia, e o agente usa o baralho embutido.

export const CDN = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/decks/'
export const RAW = 'https://raw.githubusercontent.com/L1NDS0N/the-exorcist-beam/main/data/decks/'
const KEY = 'hy300.decks.'
const FRESH = 6 * 3600_000 // índice: revalida depois disso
const TIMEOUT = 10_000

export type Entry = { w: string; d: 1 | 2 | 3; alt?: string[]; hint?: string; emoji?: string }
export type DeckInfo = { id: string; title: string; games: string[]; path: string; count: number; levels: number[]; hash: string; note?: string }
export type Index = { schema: number; version: string; decks: DeckInfo[] }
/** O que vai ao agente (webCard no Go). */
export type Card = { word: string; theme: string; d: number; alt?: string[]; hint?: string; emoji?: string }

type Opts = { fetch?: typeof fetch; now?: number }

async function get(path: string, f: typeof fetch): Promise<unknown> {
  let last: unknown
  for (const base of [CDN, RAW]) {
    const ctl = new AbortController()
    const t = setTimeout(() => ctl.abort(), TIMEOUT)
    try {
      const r = await f(base + path, { signal: ctl.signal })
      if (r.ok) return await r.json()
      last = new Error('HTTP ' + r.status)
    } catch (e) { last = e } finally { clearTimeout(t) }
  }
  throw last
}

function read<T>(k: string): T | null {
  try { return JSON.parse(localStorage.getItem(KEY + k) ?? 'null') } catch { return null }
}
function write(k: string, v: unknown) {
  try { localStorage.setItem(KEY + k, JSON.stringify(v)) } catch { /* sem espaço: segue sem cache */ }
}

let pending: Promise<Index | null> | null = null

async function refresh(o: Opts): Promise<Index | null> {
  pending ??= (async () => {
    try {
      const idx = await get('index.json', o.fetch ?? fetch) as Index
      if (!Array.isArray(idx?.decks)) return null
      write('index', { at: o.now ?? Date.now(), idx })
      return idx
    } catch { return null } finally { pending = null }
  })()
  return pending
}

/** Índice dos baralhos: cache na hora (revalida por trás se velho) ou rede. */
export async function deckIndex(o: Opts = {}): Promise<Index | null> {
  const c = read<{ at: number; idx: Index }>('index')
  if (c?.idx) {
    if ((o.now ?? Date.now()) - c.at > FRESH) void refresh(o)
    return c.idx
  }
  return refresh(o)
}

/** Entradas de um baralho; cache pelo hash do índice. Sem rede: o cache que houver. */
export async function deckEntries(id: string, o: Opts = {}): Promise<Entry[]> {
  const idx = await deckIndex(o)
  const info = idx?.decks.find((d) => d.id === id)
  const c = read<{ hash: string; entries: Entry[] }>('deck.' + id)
  if (c && (!info || c.hash === info.hash)) return c.entries
  if (!info) return []
  try {
    const j = await get(info.path + '?v=' + info.hash, o.fetch ?? fetch) as { entries: Entry[] }
    if (Array.isArray(j?.entries)) {
      write('deck.' + id, { hash: info.hash, entries: j.entries })
      return j.entries
    }
  } catch { /* sem rede: usa o cache velho */ }
  return c?.entries ?? []
}

export const LEVEL: Record<string, number> = { facil: 1, medio: 2, dificil: 3 }

export function shuffle<T>(list: T[]): T[] {
  for (let i = list.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [list[i], list[j]] = [list[j], list[i]]
  }
  return list
}

/**
 * Sorteia o monte da partida: baralhos `ids` (vazio = todos do jogo), filtrados pela
 * dificuldade ("" = misto: vai de tudo e o agente sobe a dificuldade com a partida),
 * embaralhados e cortados em `max` para a mensagem ao agente ficar pequena.
 */
export async function drawCards(game: string, ids: string[], level: string, o: Opts & { max?: number } = {}): Promise<Card[]> {
  const idx = await deckIndex(o)
  if (!idx) return []
  const pick = ids.length ? ids : idx.decks.filter((d) => d.games.includes(game)).map((d) => d.id)
  const decks = await Promise.all(pick.map(async (id) => {
    const title = idx.decks.find((d) => d.id === id)?.title ?? id
    return (await deckEntries(id, o)).map((e): Card => ({ word: e.w, theme: title, d: e.d, alt: e.alt, hint: e.hint, emoji: e.emoji }))
  }))
  const n = LEVEL[level]
  const all = decks.flat().filter((c) => !n || c.d === n)
  return shuffle(all).slice(0, o.max ?? 600)
}

/** Temas que o agente conhece no baralho embutido (sem rede). */
const EMBEDDED = new Set(['', 'animais', 'comida', 'casa', 'lugares', 'profissoes', 'coisas', 'natureza', 'festa'])

/**
 * Opções do jogo com o monte do repertório. Tema fora do baralho embutido vira ""
 * para o agente ter fallback se o monte não vier.
 */
export async function withDeck<T extends { theme?: string; level?: string }>(game: string, o: T, opts: Opts = {}): Promise<T & { cards: Card[] }> {
  const theme = o.theme ?? ''
  const cards = await drawCards(game, theme ? [theme] : [], o.level ?? '', opts)
  return { ...o, theme: EMBEDDED.has(theme) ? theme : '', cards }
}

/** Temas de palavras (mesmos ids dos baralhos de data/decks). */
export const wordThemes: [string, string][] = [['', 'Todos'], ['animais', 'Animais'], ['comida', 'Comida e bebida'], ['frutas', 'Frutas e verduras'], ['casa', 'Casa'],
  ['coisas', 'Coisas e objetos'], ['lugares', 'Lugares'], ['profissoes', 'Profissões'], ['natureza', 'Natureza'], ['corpo', 'Corpo e saúde'],
  ['festa', 'Festa e sentimentos'], ['acoes', 'Ações'], ['esportes', 'Esportes e lazer'], ['escola', 'Escola e escritório'], ['roupas', 'Roupas e acessórios'],
  ['transportes', 'Transportes'], ['musica', 'Música'], ['tecnologia', 'Tecnologia'], ['fantasia', 'Fantasia e folclore'], ['brasil', 'Coisas do Brasil'],
  ['paises', 'Países'], ['cidades', 'Cidades do Brasil']]

export const levelChoices: [string, string][] = [['', 'Misto (sobe aos poucos)'], ['facil', 'Fácil'], ['medio', 'Médio'], ['dificil', 'Difícil']]
