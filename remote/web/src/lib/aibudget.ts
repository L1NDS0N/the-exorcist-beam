/**
 * Orçamento da IA nos jogos: limita a falação, evita frases repetidas e para de chamar o
 * provedor quando a cota acaba (backoff + disjuntor), caindo para jogadas simples locais.
 * Tudo puro e testável (o relógio entra por parâmetro).
 */

export type Talk = 'off' | 'pouca' | 'normal' | 'zoeira'
export const talkLevels: { id: Talk; label: string }[] = [
  { id: 'off', label: 'Desligada' }, { id: 'pouca', label: 'Pouca' }, { id: 'normal', label: 'Normal' }, { id: 'zoeira', label: 'Zoeira' },
]
/** Intervalo mínimo entre falas, em ms (mesmo a Zoeira tem teto). */
export const talkGap: Record<Talk, number> = { off: Infinity, pouca: 60_000, normal: 30_000, zoeira: 20_000 }

const TALK_KEY = 'hy300.ai.talk'
export function loadTalk(store: Pick<Storage, 'getItem'> = globalThis.localStorage): Talk {
  const v = store?.getItem(TALK_KEY)
  return v === 'off' || v === 'normal' || v === 'zoeira' || v === 'pouca' ? v : 'pouca'
}
export const saveTalk = (t: Talk, store: Pick<Storage, 'setItem'> = globalThis.localStorage) => store?.setItem(TALK_KEY, t)

/**
 * Quando a IA pode falar: no máximo uma vez por intervalo e por rodada/fase; numa espera
 * (nada mudou para ela) só uma vez; depois do fim da partida, só uma frase de despedida.
 */
export class TalkGate {
  private last = -Infinity
  private phase = ''
  private idleSpoken = false
  private endSpoken = false
  allow(o: { talk: Talk; now: number; phase: string; idle: boolean; over: boolean }): boolean {
    if (o.talk === 'off') return false
    if (o.over) return !this.endSpoken
    if (o.now - this.last < talkGap[o.talk]) return false
    if (o.phase === this.phase) return false
    if (o.idle && this.idleSpoken) return false
    return true
  }
  spoke(o: { now: number; phase: string; idle: boolean; over: boolean }) {
    this.last = o.now; this.phase = o.phase
    if (o.idle) this.idleSpoken = true
    if (o.over) this.endSpoken = true
  }
  /** Algo mudou de verdade no jogo: a próxima espera pode render uma fala. */
  progressed() { this.idleSpoken = false; this.endSpoken = false }
}

/** Texto normalizado: sem acento, emoji, pontuação e espaços extras. */
export const normalize = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
  .replace(/[^a-z0-9 ]+/g, ' ').replace(/\s+/g, ' ').trim()

function bigrams(s: string): Set<string> {
  const out = new Set<string>()
  for (let i = 0; i < s.length - 1; i++) out.add(s.slice(i, i + 2))
  return out
}
/** Parecido demais (Dice em bigramas >= limite, ou um contém o outro). */
export function similar(a: string, b: string, limit = 0.8): boolean {
  const x = normalize(a), y = normalize(b)
  if (!x || !y) return x === y
  if (x === y || (Math.min(x.length, y.length) >= 12 && (x.includes(y) || y.includes(x)))) return true
  const A = bigrams(x), B = bigrams(y)
  if (!A.size || !B.size) return false
  let n = 0
  for (const g of A) if (B.has(g)) n++
  return (2 * n) / (A.size + B.size) >= limit
}

/** Últimas falas da IA: recusa repetições. */
export class LineMemory {
  lines: string[] = []
  private max: number
  constructor(max = 15) { this.max = max }
  isRepeat(s: string) { return this.lines.some((l) => similar(l, s)) }
  add(s: string) { this.lines.push(s); if (this.lines.length > this.max) this.lines.shift() }
}

export const isQuota = (status: number) => status === 429 || status === 402

/**
 * Backoff exponencial e disjuntor da partida: cada falha dobra a espera (respeitando o
 * Retry-After); depois de `trip` falhas seguidas, a IA para de chamar até a próxima partida.
 */
export class Breaker {
  fails = 0
  until = 0
  open = false
  private trip: number; private base: number; private cap: number
  constructor(trip = 4, base = 5_000, cap = 300_000) { this.trip = trip; this.base = base; this.cap = cap }
  canCall(now: number) { return !this.open && now >= this.until }
  ok() { this.fails = 0; this.until = 0 }
  fail(now: number, retryAfterMs?: number) {
    this.fails++
    if (this.fails >= this.trip) { this.open = true; return }
    const wait = Math.min(this.cap, this.base * 2 ** (this.fails - 1))
    this.until = now + Math.max(wait, retryAfterMs ?? 0)
  }
  reset() { this.fails = 0; this.until = 0; this.open = false }
}

/** Retry-After em ms (segundos ou data HTTP). */
export function retryAfterMs(v: string | null | undefined, now = Date.now()): number | undefined {
  if (!v) return undefined
  const n = Number(v)
  if (Number.isFinite(n)) return Math.max(0, n * 1000)
  const t = Date.parse(v)
  return Number.isNaN(t) ? undefined : Math.max(0, t - now)
}

type View = Record<string, unknown> | null | undefined
const pickFrom = <T,>(xs: T[], rand: () => number) => xs[Math.floor(rand() * xs.length)]

/**
 * Jogada simples local, sem IA, para quando a cota acaba: escolhe uma opção de múltipla
 * escolha, uma letra comum na forca, ou fica quieta. Devolve null se não souber jogar.
 */
export function fallbackMove(game: string | undefined, view: View, rand: () => number = Math.random): { kind: string; data?: unknown } | null {
  if (!view || typeof view !== 'object') return null
  const v = view as Record<string, any>
  const q = v.q as { opts?: unknown[] } | undefined
  if (game === 'forca' && v.phase === 'play') {
    const used = new Set(((v.used ?? []) as string[]).map((x) => String(x).toUpperCase()))
    const l = [...'AEOSRINTDMULCP'].find((c) => !used.has(c))
    return l ? { kind: 'letter', data: l } : null
  }
  if ((game === 'bandeiras' || game === 'escada') && v.phase === 'ask' && Array.isArray(q?.opts) && q!.opts.length) {
    if (game === 'escada' && v.playing === false) return { kind: 'vote', data: Math.floor(rand() * q!.opts.length) }
    const cut = new Set((v.cut ?? []) as number[])
    const idx = q!.opts.map((_, i) => i).filter((i) => !cut.has(i))
    return idx.length ? { kind: 'pick', data: pickFrom(idx, rand) } : null
  }
  if ((game === 'adedanha' || game === 'stopimg') && v.phase === 'vote') return { kind: 'ready' }
  if (game === 'royale' && v.phase === 'place') return { kind: 'ready' }
  return null
}
