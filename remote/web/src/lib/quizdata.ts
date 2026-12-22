/**
 * Repertório dos quizzes (data/quiz no repositório). O navegador baixa pelo jsDelivr,
 * guarda por versão no localStorage e escolhe a pergunta sem repetir (LRU local); o
 * projetor recebe uma pergunta por vez e ainda recusa repetidas na mesma sala.
 */

export const QUIZ_BASE = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/quiz/'

export type Country = { c: string; n: string; cap: string; ct: string; d: number; alt?: string[]; capAlt?: string[] }
export type Question = { id: string; d: number; q: string; a: string[]; img?: string; credit?: string }
export type Category = { id: string; nome: string; arquivo: string; total: number }
export type QuizIndex = { schema: number; versao: string; paises: { arquivo: string; total: number }; perguntas: Category[] }

/** O que vai para o projetor no kind "feed". */
export type Feed = { n: number; id: string; q: string; img?: string; credit?: string; a?: string[]; answers?: string[]; label?: string }

const KEY = 'hy300.quizdata'
const SEEN = 'hy300.quizseen'
const MAX_SEEN = 3000

const base = () => localStorage.getItem('hy300.quizBase') || QUIZ_BASE

type Store = { versao: string; files: Record<string, unknown> }
function readStore(): Store | null {
  try { return JSON.parse(localStorage.getItem(KEY) ?? 'null') } catch { return null }
}

let index: Promise<QuizIndex> | null = null

/** index.json; sem rede, usa o último guardado. */
export function quizIndex(): Promise<QuizIndex> {
  index ??= fetch(base() + 'index.json').then((r) => {
    if (!r.ok) throw new Error(`HTTP ${r.status}`)
    return r.json() as Promise<QuizIndex>
  }).catch((e) => {
    const s = readStore()?.files['index.json'] as QuizIndex | undefined
    if (s) return s
    index = null
    throw e
  })
  return index
}

/** Um arquivo do repertório, com cache pela versão do índice. */
export async function quizFile<T>(path: string): Promise<T> {
  const idx = await quizIndex()
  let s = readStore()
  if (s?.versao !== idx.versao) s = { versao: idx.versao, files: { 'index.json': idx } }
  if (s.files[path]) return s.files[path] as T
  const r = await fetch(`${base()}${path}?v=${idx.versao}`)
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  const data = await r.json()
  s.files[path] = data
  try { localStorage.setItem(KEY, JSON.stringify(s)) } catch { /* cheio: fica só na memória desta vez */ }
  return data as T
}

// ---- não repetição: ids vistos neste navegador, do mais antigo ao mais novo ----

export function seenList(): string[] {
  try { return JSON.parse(localStorage.getItem(SEEN) ?? '[]') } catch { return [] }
}
export function markSeen(id: string) {
  const l = seenList().filter((x) => x !== id)
  l.push(id)
  localStorage.setItem(SEEN, JSON.stringify(l.slice(-MAX_SEEN)))
}

/**
 * Sorteia um item que não saiu (nem aqui, nem em skip); se todos já saíram, o que saiu
 * há mais tempo. rnd é injetável para os testes.
 */
export function pickFresh<T>(items: T[], id: (x: T) => string, skip: Set<string>, rnd = Math.random): T | undefined {
  const pool = items.filter((x) => !skip.has(id(x)))
  if (!pool.length) return undefined
  const seen = seenList()
  const fresh = pool.filter((x) => !seen.includes(id(x)))
  if (fresh.length) return fresh[Math.floor(rnd() * fresh.length)]
  const age = new Map(seen.map((s, i) => [s, i]))
  return pool.reduce((a, b) => ((age.get(id(a)) ?? 0) <= (age.get(id(b)) ?? 0) ? a : b))
}

function shuffle<T>(l: T[], rnd = Math.random): T[] {
  const a = [...l]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(rnd() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

export const flagURL = (code: string) => `https://flagcdn.com/w640/${code}.png`

export type FlagOpt = { mode: 'escolha' | 'digitar'; kind: 'bandeira' | 'capital'; continents: string[]; level: number }

/** Países que valem para os filtros (nível 1 = só famosos, 2 = até médios, 3 = todos). */
export const flagPool = (all: Country[], o: Pick<FlagOpt, 'continents' | 'level'>) =>
  all.filter((c) => c.d <= o.level && (!o.continents.length || o.continents.includes(c.ct)))

/** Monta a pergunta de um país; as opções erradas vêm de preferência do mesmo continente. */
export function flagFeed(n: number, c: Country, all: Country[], o: FlagOpt, rnd = Math.random): Feed {
  const cap = o.kind === 'capital'
  const right = cap ? c.cap : c.n
  const base: Feed = cap
    ? { n, id: `cap:${c.c}`, q: `Qual é a capital de ${c.n}?`, img: flagURL(c.c) }
    : { n, id: `flag:${c.c}`, q: 'De que país é esta bandeira?', img: flagURL(c.c) }
  if (o.mode === 'digitar') return { ...base, answers: [right, ...((cap ? c.capAlt : c.alt) ?? [])], label: right }
  const val = (x: Country) => (cap ? x.cap : x.n)
  const others = all.filter((x) => x.c !== c.c && val(x) !== right)
  const near = shuffle(others.filter((x) => x.ct === c.ct), rnd)
  const far = shuffle(others.filter((x) => x.ct !== c.ct), rnd)
  const wrong: string[] = []
  for (const x of [...near, ...far]) if (wrong.length < 3 && !wrong.includes(val(x))) wrong.push(val(x))
  return { ...base, a: [right, ...wrong] }
}

/** Pergunta da Escada: dificuldade pedida, ou a mais próxima que ainda tiver pergunta nova. */
export function ladderPick(qs: Question[], level: number, skip: Set<string>, rnd = Math.random): Question | undefined {
  for (const dist of [0, 1, -1, 2, -2, 3, -3, 4, -4]) {
    const q = pickFresh(qs.filter((x) => x.d === level + dist), (x) => x.id, skip, rnd)
    if (q && !seenList().includes(q.id)) return q
  }
  return pickFresh(qs, (x) => x.id, skip, rnd)
}

export async function allQuestions(categories: string[]): Promise<Question[]> {
  const idx = await quizIndex()
  const cats = idx.perguntas.filter((c) => !categories.length || categories.includes(c.id))
  const files = await Promise.all(cats.map((c) => quizFile<{ perguntas: Question[] }>(c.arquivo)))
  return files.flatMap((f) => f.perguntas)
}

export async function allCountries(): Promise<Country[]> {
  const idx = await quizIndex()
  return (await quizFile<{ paises: Country[] }>(idx.paises.arquivo)).paises
}
