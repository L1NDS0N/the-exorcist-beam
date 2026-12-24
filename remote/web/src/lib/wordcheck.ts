import { deckEntries, deckIndex } from './decks'
import { shuffle } from './util'

/**
 * Conferência de respostas pelo repertório (data/decks, #108). Quem confere é o
 * celular de quem responde: baixa o baralho uma vez (cache por hash) e manda ao
 * projetor só "known" (está na lista). Fora da lista não é recusado: passa com "?"
 * e o anfitrião decide.
 */

export const foldWord = (w: string) => w.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/[^a-z0-9]+/g, ' ').trim()

const sets = new Map<string, Promise<Set<string>>>()

/** Palavras (e variantes) do baralho, já sem acento. Sem rede e sem cache: vazio. */
export function knownSet(deck: string): Promise<Set<string>> {
  let s = sets.get(deck)
  if (!s) {
    s = deckEntries(deck).then((es) => new Set(es.flatMap((e) => [e.w, ...(e.alt ?? [])]).map(foldWord))).catch(() => new Set<string>())
    sets.set(deck, s)
  }
  return s
}

/** A palavra está em algum dos baralhos? */
export async function isKnown(word: string, decks: string[]): Promise<boolean> {
  const w = foldWord(word)
  for (const d of decks) if (d && (await knownSet(d)).has(w)) return true
  return false
}

/** Categorias da Batata Quente: título curto e letras que têm pelo menos 4 respostas. */
export const batataDecks: [string, string][] = [['animais', 'Animal'], ['frutas', 'Fruta, verdura ou legume'], ['comida', 'Comida ou bebida'],
  ['casa', 'Coisa de casa'], ['coisas', 'Objeto'], ['profissoes', 'Profissão'], ['lugares', 'Lugar'], ['corpo', 'Parte do corpo ou saúde'],
  ['esportes', 'Esporte ou lazer'], ['roupas', 'Roupa ou acessório'], ['transportes', 'Transporte'], ['musica', 'Música ou instrumento'],
  ['paises', 'País'], ['cidades', 'Cidade do Brasil'], ['escola', 'Coisa de escola'], ['tecnologia', 'Tecnologia'], ['natureza', 'Natureza']]

export async function batataCategories(ids: string[]): Promise<{ id: string; title: string; letters: string }[]> {
  if (!(await deckIndex())) return []
  const out = await Promise.all(ids.map(async (id) => {
    const count: Record<string, number> = {}
    for (const w of await knownSet(id)) { const l = w[0]?.toUpperCase(); if (l && l >= 'A' && l <= 'Z') count[l] = (count[l] ?? 0) + 1 }
    const letters = Object.keys(count).filter((l) => count[l] >= 4 && !'KWYXQ'.includes(l)).join('')
    return { id, title: batataDecks.find((d) => d[0] === id)?.[1] ?? id, letters }
  }))
  return out.filter((c) => c.letters.length > 0)
}

/** Fotos do Stop de Imagens (data/stop-imagens), mesmo CDN do repertório. */
export type StopImage = { id: string; title: string; cat: string; url: string; page: string; author: string; license: string }
const IMG = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/stop-imagens/index.json'
const IMG_RAW = 'https://raw.githubusercontent.com/L1NDS0N/the-exorcist-beam/main/data/stop-imagens/index.json'
const IMG_KEY = 'hy300.stopimg'

export async function stopImages(n: number, f: typeof fetch = fetch): Promise<StopImage[]> {
  let list: StopImage[] = []
  for (const u of [IMG, IMG_RAW]) {
    try {
      const j = await (await f(u)).json() as { images?: StopImage[] }
      if (Array.isArray(j.images)) { list = j.images; localStorage.setItem(IMG_KEY, JSON.stringify(list)); break }
    } catch { /* tenta o próximo */ }
  }
  if (!list.length) try { list = JSON.parse(localStorage.getItem(IMG_KEY) ?? '[]') } catch { /* sem cache */ }
  return shuffle(list).slice(0, n)
}
