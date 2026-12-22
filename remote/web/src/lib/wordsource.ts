// Banco de palavras dos jogos vindo de APIs públicas sem chave (#90).
// Quem busca é o navegador (o projetor não baixa nada pesado). Cada categoria fica
// em cache no localStorage por alguns dias; sem rede, o jogo usa o baralho embutido
// do agente. Serviço genérico: qualquer jogo de palavras pode usar `fetchWords`.

export type Level = 'facil' | 'medio' | 'dificil'
export type Word = { word: string; theme: string; level: Level }

type Source =
  | { kind: 'wikidata'; where: string; min: number; words?: number }
  | { kind: 'ibge' }

export type Category = { id: string; name: string; src: Source }

const sub = (...classes: string[]) => `VALUES ?c { ${classes.map((c) => 'wd:' + c).join(' ')} } ?i wdt:P31|wdt:P279 ?c .`

/** Categorias. `min` = sitelinks mínimos (corta o obscuro); `words` = palavras no máximo. */
export const categories: Category[] = [
  { id: 'animais', name: 'Animais', src: { kind: 'wikidata', where: `?i wdt:P31 wd:Q16521 ; wdt:P1034|wdt:P2250|wdt:P3063 ?v .`, min: 25 } },
  { id: 'frutas', name: 'Frutas', src: { kind: 'wikidata', where: sub('Q1364', 'Q3314483'), min: 8 } },
  { id: 'comidas', name: 'Comidas', src: { kind: 'wikidata', where: sub('Q746549', 'Q2095'), min: 12 } },
  { id: 'profissoes', name: 'Profissões', src: { kind: 'wikidata', where: sub('Q28640', 'Q12737077'), min: 15 } },
  { id: 'objetos', name: 'Objetos', src: { kind: 'wikidata', where: sub('Q39546', 'Q14745', 'Q212920', 'Q987767', 'Q1183543'), min: 15 } },
  { id: 'paises', name: 'Países', src: { kind: 'wikidata', where: `?i wdt:P31 wd:Q6256 .`, min: 0 } },
  { id: 'cidades', name: 'Cidades do Brasil', src: { kind: 'ibge' } },
  { id: 'esportes', name: 'Esportes', src: { kind: 'wikidata', where: sub('Q31629', 'Q349'), min: 15 } },
  { id: 'instrumentos', name: 'Instrumentos musicais', src: { kind: 'wikidata', where: sub('Q34379'), min: 12 } },
  { id: 'filmes', name: 'Filmes', src: { kind: 'wikidata', where: `?i wdt:P31 wd:Q11424 .`, min: 60, words: 3 } },
  { id: 'famosos', name: 'Famosos do Brasil', src: { kind: 'wikidata', where: `?i wdt:P27 wd:Q155 ; wdt:P31 wd:Q5 .`, min: 45, words: 3 } },
  { id: 'personagens', name: 'Personagens', src: { kind: 'wikidata', where: sub('Q95074', 'Q15632617', 'Q15773347'), min: 35, words: 3 } },
]

export const WIKIDATA = 'https://query.wikidata.org/sparql'
export const IBGE = 'https://servicodados.ibge.gov.br/api/v1/localidades/municipios?view=nivelado'
export const LIMIT = 500
const TTL = 4 * 24 * 3600_000
const TIMEOUT = 12_000
const KEY = 'hy300.words.'

/** SPARQL de uma categoria: rótulo pt e popularidade (sitelinks). */
export function sparql(src: Extract<Source, { kind: 'wikidata' }>): string {
  // Prefere o rótulo pt-br; senão, o pt.
  const label = `OPTIONAL { ?i rdfs:label ?b . FILTER(lang(?b) = "pt-br") } ?i rdfs:label ?p . FILTER(lang(?p) = "pt") BIND(COALESCE(?b, ?p) AS ?l)`
  return `SELECT ?l (MAX(?s) AS ?n) WHERE { ${src.where} ?i wikibase:sitelinks ?s . FILTER(?s >= ${src.min}) ${label} } GROUP BY ?l ORDER BY DESC(?n) LIMIT ${LIMIT}`
}

/** Aceita palavras curtas e limpas: sem números, parênteses, siglas ou nomes longos. */
export function goodWord(w: string, words = 1): boolean {
  w = w.trim()
  if (w.length < 2 || w.length > 24) return false
  if (/[\d()[\]{}:/,;"_.!?&+@#]/.test(w)) return false
  if (w.split(/\s+/).length > words) return false
  if (words === 1 && w === w.toUpperCase()) return false // sigla
  if (words === 1 && /^[A-Z][a-z]+ [a-z]+$/.test(w)) return false // nome científico
  return /^[\p{L}][\p{L}\p{M}' -]*$/u.test(w)
}

const fold = (w: string) => w.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().trim()

/** Divide a lista (já em ordem de popularidade) em terços: fácil, médio, difícil. */
export function bucket(list: { word: string; n: number }[], theme: string, words = 1): Word[] {
  const seen = new Set<string>()
  const clean = list.filter((x) => {
    const k = fold(x.word)
    if (!goodWord(x.word, words) || seen.has(k)) return false
    seen.add(k)
    return true
  }).sort((a, b) => b.n - a.n)
  const third = Math.ceil(clean.length / 3)
  return clean.map((x, i) => ({ word: words === 1 ? x.word.toLowerCase() : x.word, theme, level: (['facil', 'medio', 'dificil'] as Level[])[Math.floor(i / third)] }))
}

const capitais = new Set(['Rio Branco', 'Maceió', 'Macapá', 'Manaus', 'Salvador', 'Fortaleza', 'Brasília', 'Vitória', 'Goiânia', 'São Luís', 'Cuiabá',
  'Campo Grande', 'Belo Horizonte', 'Belém', 'João Pessoa', 'Curitiba', 'Recife', 'Teresina', 'Rio de Janeiro', 'Natal', 'Porto Alegre', 'Porto Velho',
  'Boa Vista', 'Florianópolis', 'São Paulo', 'Aracaju', 'Palmas'])

async function get(url: string, f: typeof fetch): Promise<unknown> {
  const ctl = new AbortController()
  const t = setTimeout(() => ctl.abort(), TIMEOUT)
  try {
    const r = await f(url, { signal: ctl.signal, headers: { Accept: 'application/json' } })
    if (!r.ok) throw new Error('HTTP ' + r.status)
    return await r.json()
  } finally { clearTimeout(t) }
}

async function load(c: Category, f: typeof fetch): Promise<Word[]> {
  if (c.src.kind === 'ibge') {
    const rows = await get(IBGE, f) as { 'municipio-nome': string }[]
    const names = [...new Set(rows.map((r) => r['municipio-nome']))].filter((n) => goodWord(n, 3))
    // Capitais são fáceis; nomes curtos médios; o resto difícil.
    return names.map((word) => ({ word, theme: c.name, level: capitais.has(word) ? 'facil' : word.length <= 7 ? 'medio' : 'dificil' }))
  }
  const url = `${WIKIDATA}?format=json&query=${encodeURIComponent(sparql(c.src))}`
  const j = await get(url, f) as { results: { bindings: { l: { value: string }; n: { value: string } }[] } }
  return bucket(j.results.bindings.map((b) => ({ word: b.l.value, n: Number(b.n.value) })), c.name, c.src.words ?? 1)
}

type Cached = { at: number; words: Word[] }

/** Palavras de uma categoria: cache (dias) → API → cache vencido → []. */
export async function categoryWords(id: string, opts: { fetch?: typeof fetch; now?: number } = {}): Promise<Word[]> {
  const c = categories.find((x) => x.id === id)
  if (!c) return []
  const now = opts.now ?? Date.now()
  let old: Cached | null = null
  try { old = JSON.parse(localStorage.getItem(KEY + id) ?? 'null') } catch { /* cache estragado */ }
  if (old && now - old.at < TTL && old.words.length) return old.words
  try {
    const words = await load(c, opts.fetch ?? fetch)
    if (words.length) {
      try { localStorage.setItem(KEY + id, JSON.stringify({ at: now, words })) } catch { /* sem espaço: segue sem cache */ }
      return words
    }
  } catch { /* sem rede ou API fora: usa o que tiver */ }
  return old?.words ?? []
}

/**
 * Busca várias categorias (em paralelo, uma requisição por categoria) e filtra pela
 * dificuldade ("" = todas). Embaralha e corta em `max` para a mensagem ao agente ficar
 * pequena. Lista vazia = usar o baralho embutido.
 */
export async function fetchWords(ids: string[], level: string, opts: { fetch?: typeof fetch; now?: number; max?: number } = {}): Promise<Word[]> {
  const all = (await Promise.all(ids.map((id) => categoryWords(id, opts)))).flat()
  const list = level ? all.filter((w) => w.level === level) : all
  for (let i = list.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [list[i], list[j]] = [list[j], list[i]]
  }
  return list.slice(0, opts.max ?? 600)
}

export const DICIONARIO = 'https://api.dicionario-aberto.net/word/'

/**
 * A palavra existe no Dicionário Aberto? true/false; null quando não deu para saber
 * (sem rede, API fora): o jogo então aceita, como hoje. Para Bomba/Adedanha.
 */
export async function wordExists(word: string, opts: { fetch?: typeof fetch } = {}): Promise<boolean | null> {
  const w = word.trim().toLowerCase()
  if (!w) return false
  try {
    const list = await get(DICIONARIO + encodeURIComponent(w), opts.fetch ?? fetch)
    return Array.isArray(list) && list.length > 0
  } catch { return null }
}
