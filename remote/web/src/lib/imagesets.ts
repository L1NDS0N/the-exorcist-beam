/**
 * Bibliotecas de imagens abertas dos jogos de figuras (#108): Jogo da Memória e
 * Quebra-cabeça Revelado. Só URLs (nada no bundle nem no projetor):
 * - Noto Emoji (Google, CC BY 4.0), em PNG parado de 512 px;
 * - bandeiras do flagcdn (países de data/quiz);
 * - Pokémon pela arte oficial do repositório de sprites do PokeAPI;
 * - pratos do TheMealDB (API aberta, sem chave);
 * - listas com fotos do Wikimedia Commons em data/memoria e data/quebracabeca
 *   (licença livre, crédito em cada item), pelo jsDelivr com cache por versão.
 * O projetor recusa qualquer outro host (GameImageOK no agente).
 */
import { emojis, NOTO_CREDIT } from './emoji'
import { allCountries, flagURL } from './quizdata'

export const DATA = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/'
const RAW = 'https://raw.githubusercontent.com/L1NDS0N/the-exorcist-beam/main/data/'
const KEY = 'hy300.imagesets.'
export const POKE_CREDIT = 'Pokémon: arte oficial via PokeAPI/sprites; Pokémon © Nintendo, Game Freak, Creatures'
export const MEAL_CREDIT = 'Fotos de pratos: TheMealDB (API aberta)'
export const FLAG_CREDIT = 'Bandeiras: flagcdn.com (domínio público)'

export type Pic = { img: string; label: string; credit?: string }

export const notoPng = (cp: string) => `https://fonts.gstatic.com/s/e/notoemoji/latest/${cp.toLowerCase()}/512.png`
export const pokeArt = (n: number) => `https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/pokemon/other/official-artwork/${n}.png`

function cached<T>(k: string): T | null {
  try { return JSON.parse(localStorage.getItem(KEY + k) ?? 'null') } catch { return null }
}
function keep(k: string, v: unknown) {
  try { localStorage.setItem(KEY + k, JSON.stringify(v)) } catch { /* sem espaço: segue sem cache */ }
}

/** JSON de data/<path> (jsDelivr, depois raw do GitHub, depois o último guardado). */
export async function dataFile<T>(path: string): Promise<T> {
  const base = localStorage.getItem('hy300.dataBase')
  for (const b of base ? [base] : [DATA, RAW]) {
    try {
      const r = await fetch(b + path, { cache: 'no-cache' })
      if (r.ok) { const j = await r.json(); keep(path, j); return j as T }
    } catch { /* tenta a próxima */ }
  }
  const c = cached<T>(path)
  if (c) return c
  throw new Error('Sem rede para baixar as imagens')
}

export function shuffle<T>(xs: T[], rnd = Math.random): T[] {
  const a = [...xs]
  for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(rnd() * (i + 1)); [a[i], a[j]] = [a[j], a[i]] }
  return a
}

// ---------- Jogo da Memória ----------

export type MemTheme = { id: string; name: string; credit: string; load: () => Promise<Pic[]> }
type MemList = { id: string; nome: string; credit: string; itens: Pic[] }

const emojiTheme = (cat: string, name: string): MemTheme => ({
  id: 'emoji-' + cat, name, credit: NOTO_CREDIT,
  load: async () => emojis.filter((e) => e.cat === cat).map((e) => ({ img: notoPng(e.cp), label: e.name.split(' ')[0] })),
})

async function mealdb(cat: string): Promise<Pic[]> {
  const k = 'mealdb-' + cat
  try {
    const r = await fetch(`https://www.themealdb.com/api/json/v1/1/filter.php?c=${encodeURIComponent(cat)}`)
    const j = (await r.json()) as { meals?: { strMeal: string; strMealThumb: string }[] }
    const out = (j.meals ?? []).filter((m) => m.strMealThumb.startsWith('https://www.themealdb.com/images/'))
      .map((m) => ({ img: m.strMealThumb + '/preview', label: m.strMeal }))
    if (out.length) keep(k, out)
    return out
  } catch { return cached<Pic[]>(k) ?? [] }
}

/** Temas fixos; os de data/memoria entram depois (memThemes). */
export const builtinThemes: MemTheme[] = [
  emojiTheme('Animais', 'Animais (emoji)'),
  emojiTheme('Comida', 'Comidas (emoji)'),
  emojiTheme('Rostos', 'Carinhas (emoji)'),
  emojiTheme('Festa e jogos', 'Festa e jogos (emoji)'),
  emojiTheme('Natureza e clima', 'Natureza (emoji)'),
  { id: 'bandeiras', name: 'Bandeiras', credit: FLAG_CREDIT,
    load: async () => (await allCountries()).filter((c) => c.d <= 2).map((c) => ({ img: flagURL(c.c), label: c.n })) },
  { id: 'pokemon', name: 'Pokémon (1ª geração)', credit: POKE_CREDIT,
    load: async () => Array.from({ length: 151 }, (_, i) => ({ img: pokeArt(i + 1), label: '#' + (i + 1) })) },
  { id: 'doces', name: 'Sobremesas (fotos)', credit: MEAL_CREDIT, load: () => mealdb('Dessert') },
  { id: 'massas', name: 'Massas (fotos)', credit: MEAL_CREDIT, load: () => mealdb('Pasta') },
]

/** Temas fixos + listas de data/memoria/index.json (sem rede: só os fixos). */
export async function memThemes(): Promise<MemTheme[]> {
  try {
    const idx = await dataFile<{ temas: MemList[] }>('memoria/index.json')
    const extra = (idx.temas ?? []).map((t): MemTheme => ({ id: 'lista-' + t.id, name: t.nome, credit: t.credit, load: async () => t.itens }))
    return [...builtinThemes, ...extra]
  } catch { return builtinThemes }
}

/** Sorteia n imagens diferentes do tema. */
export async function memPick(t: MemTheme, n: number, rnd = Math.random): Promise<Pic[]> {
  const all = await t.load()
  const uniq = [...new Map(all.map((p) => [p.img, p])).values()]
  return shuffle(uniq, rnd).slice(0, n)
}

// ---------- Quebra-cabeça Revelado ----------

/** Item de data/quebracabeca/index.json: nome, outros nomes aceitos, categoria e dificuldade. */
export type QcEntry = { id: string; n: string; alt?: string[]; cat: string; d: number; img: string; credit: string }
export type QcIndex = { schema: number; versao: string; categorias: Record<string, string>; itens: QcEntry[] }
/** O que vai ao agente (qcItem no Go). */
export type QcItem = { img: string; name: string; answers: string[]; cat: string; credit: string }

const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

export async function pokeNames(): Promise<string[]> {
  const c = cached<string[]>('pokenames')
  if (c?.length === 151) return c
  const r = await fetch('https://pokeapi.co/api/v2/pokemon-species?limit=151')
  const j = (await r.json()) as { results: { name: string }[] }
  const names = j.results.map((x) => cap(x.name))
  keep('pokenames', names)
  return names
}

/** Categorias oferecidas no Quebra-cabeça (além das de data/quebracabeca). */
export const QC_BUILTIN: Record<string, string> = { bandeiras: 'Bandeiras', pokemon: 'Pokémon' }

/** Monta as rodadas: mistura as categorias escolhidas e corta na dificuldade. */
export async function qcRounds(cats: string[], level: number, rounds: number, rnd = Math.random): Promise<QcItem[]> {
  const pool: QcItem[] = []
  const want = (c: string) => !cats.length || cats.includes(c)
  try {
    const idx = await dataFile<QcIndex>('quebracabeca/index.json')
    for (const e of idx.itens) {
      if (want(e.cat) && e.d <= level) pool.push({ img: e.img, name: e.n, answers: e.alt ?? [], cat: idx.categorias[e.cat] ?? e.cat, credit: e.credit })
    }
  } catch { /* sem a lista: segue com as fontes fixas */ }
  if (want('bandeiras')) {
    try {
      for (const c of await allCountries()) {
        if (c.d <= level) pool.push({ img: flagURL(c.c), name: c.n, answers: c.alt ?? [], cat: 'Bandeiras', credit: FLAG_CREDIT })
      }
    } catch { /* sem rede */ }
  }
  if (want('pokemon')) {
    try {
      const names = await pokeNames()
      const upto = level <= 1 ? 30 : level === 2 ? 80 : 151 // os primeiros são os mais famosos
      names.slice(0, upto).forEach((n, i) => pool.push({ img: pokeArt(i + 1), name: n, answers: [], cat: 'Pokémon', credit: POKE_CREDIT }))
    } catch { /* sem rede */ }
  }
  const seen = new Set<string>(cached<string[]>('qcseen') ?? [])
  const fresh = pool.filter((x) => !seen.has(x.img))
  const out = shuffle(fresh.length >= rounds ? fresh : pool, rnd).slice(0, rounds)
  keep('qcseen', [...seen, ...out.map((x) => x.img)].slice(-400))
  return out
}
