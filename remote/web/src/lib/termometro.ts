// Réguas do Termômetro (#108): data/termometro/ do repositório pelo jsDelivr, com cache
// pela versão no localStorage. O navegador do anfitrião sorteia algumas e manda ao agente
// (a mensagem ao projetor é pequena). A IA do anfitrião pode inventar réguas novas.
import { loadConfig, runTurn } from './assistant'
import { shuffle } from './decks'

export const CDN = 'https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/termometro/'
export const RAW = 'https://raw.githubusercontent.com/L1NDS0N/the-exorcist-beam/main/data/termometro/'
const KEY = 'hy300.termometro'
/** Quantas réguas vão ao agente por partida (cabe na mensagem de 4 KB). */
export const SEND = 40

export type Pair = { a: string; b: string }
type Opts = { fetch?: typeof fetch }

async function get(path: string, f: typeof fetch): Promise<unknown> {
  let last: unknown
  for (const base of [CDN, RAW]) {
    const ctl = new AbortController()
    const t = setTimeout(() => ctl.abort(), 10_000)
    try {
      const r = await f(base + path, { signal: ctl.signal })
      if (r.ok) return await r.json()
      last = new Error('HTTP ' + r.status)
    } catch (e) { last = e } finally { clearTimeout(t) }
  }
  throw last
}

/** Uma régua aceitável: dois lados curtos, sem números. */
export function goodPair(a: unknown, b: unknown): Pair | null {
  if (typeof a !== 'string' || typeof b !== 'string') return null
  const x = a.trim(), y = b.trim()
  if (!x || !y || [...x].length > 28 || [...y].length > 28 || /\d/.test(x + y) || x.toLowerCase() === y.toLowerCase()) return null
  return { a: x, b: y }
}

/** Todas as réguas do repositório; sem rede, as do cache (ou nenhuma: o agente tem as dele). */
export async function allPairs(o: Opts = {}): Promise<Pair[]> {
  const f = o.fetch ?? fetch
  let cache: { v: string; list: Pair[] } | null = null
  try { cache = JSON.parse(localStorage.getItem(KEY) ?? 'null') } catch { /* sem cache */ }
  try {
    const idx = await get('index.json', f) as { versao: string; arquivo: string }
    if (cache?.v === idx.versao) return cache.list
    const j = await get(`${idx.arquivo}?v=${idx.versao}`, f) as { reguas: [string, string][] }
    const list = (j.reguas ?? []).map(([a, b]) => goodPair(a, b)).filter((x): x is Pair => !!x)
    try { localStorage.setItem(KEY, JSON.stringify({ v: idx.versao, list })) } catch { /* sem espaço */ }
    return list
  } catch { return cache?.list ?? [] }
}

/** Sorteio da partida: as minhas/da IA primeiro, completando com o repositório. */
export async function drawPairs(extra: Pair[] = [], o: Opts = {}): Promise<Pair[]> {
  const base = shuffle(await allPairs(o))
  return [...extra, ...base].slice(0, SEND)
}

/** Lê "Frio | Quente" (um par por linha). */
export function parsePairs(text: string): Pair[] {
  return text.split('\n').map((l) => l.split(/\s*(?:\||<->|↔|;)\s*/)).map(([a, b]) => goodPair(a, b)).filter((x): x is Pair => !!x)
}

export const aiAvailable = () => !!loadConfig()

/** Pede réguas novas à IA (chaves só deste navegador). */
export async function aiPairs(theme: string, n = 12, fetchFn?: typeof fetch): Promise<Pair[]> {
  let out: Pair[] = []
  await runTurn({
    fetchFn, maxSteps: 1,
    system: 'Você cria réguas para um jogo de família em português do Brasil. Cada régua tem dois extremos opostos e curtos (até 28 letras cada, sem números), do "menos" para o "mais", ex.: Frio/Quente, Coisa de criança/Coisa de idoso, Nojento/Delicioso. Seja criativo e engraçado, nada ofensivo. Responda chamando a ferramenta reguas.',
    history: [{ role: 'user', content: `Crie ${n} réguas novas${theme.trim() ? ` sobre o tema: ${theme.trim().slice(0, 80)}` : ''}.` }],
    tools: [{ name: 'reguas', description: 'Entrega as réguas criadas.', mutating: false,
      parameters: { type: 'object', properties: { reguas: { type: 'array', items: { type: 'object', properties: { a: { type: 'string' }, b: { type: 'string' } }, required: ['a', 'b'] } } }, required: ['reguas'] } }],
    callTool: async (_name, args) => {
      const list = (args as { reguas?: { a?: unknown; b?: unknown }[] })?.reguas ?? []
      out = list.map((x) => goodPair(x?.a, x?.b)).filter((x): x is Pair => !!x).slice(0, n)
      return { ok: true }
    },
  })
  return out
}
