/** Histórico de telemetria (issue #14): contas puras sobre as amostras guardadas no navegador. */
export type Sample = {
  t: number // unix (s)
  c: number // maior temperatura (0 = sem sensor)
  cpu: number // %
  ram: number // MB livres
  swap: number // MB usados
  on: boolean // luz acesa
  play: boolean // vídeo ou música tocando
  app?: string // pacote em primeiro plano
  u?: string // quem mexeu no painel nos minutos anteriores
}
export type Range = { from: number; to: number } // unix (s)
export type Preset = 'today' | 'week' | 'month'

/** Acima disto entre duas amostras, o projetor estava desligado ou sem gravar: não conta tempo. */
export const MAX_GAP = 120
const HOUR = 3600, DAY = 24 * HOUR
const MIN_SPAN = 10 * 60, MAX_SPAN = 366 * DAY

export function presetRange(p: Preset, now: Date): Range {
  const to = Math.floor(now.getTime() / 1000)
  if (p === 'today') return { from: Math.floor(new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime() / 1000), to }
  return { from: to - (p === 'week' ? 7 : 30) * DAY, to }
}

/** Datas dos campos (AAAA-MM-DD), dias inteiros no fuso do aparelho; aceita invertidas. */
export function customRange(a: string, b: string): Range | null {
  const day = (s: string, plus = 0) => {
    const m = s.match(/^(\d{4})-(\d\d)-(\d\d)$/)
    return m ? new Date(+m[1], +m[2] - 1, +m[3] + plus).getTime() / 1000 : NaN
  }
  if (b < a) [a, b] = [b, a]
  const r = { from: day(a), to: day(b, 1) }
  return Number.isFinite(r.from) && Number.isFinite(r.to) ? r : null
}

/** factor < 1 aproxima. O instante `at` fica parado sob o dedo. */
export function zoom(r: Range, factor: number, at: number): Range {
  const span = r.to - r.from
  const next = Math.min(MAX_SPAN, Math.max(MIN_SPAN, span * factor))
  const from = at - ((at - r.from) / span) * next
  return { from, to: from + next }
}

/** Arrasta sem passar de `now`. */
export function pan(r: Range, sec: number, now: number): Range {
  const d = Math.min(sec, Math.max(0, now - r.to))
  return { from: r.from + d, to: r.to + d }
}

/** Primeiro índice com t >= alvo (lista em ordem). */
function lower(l: Sample[], t: number): number {
  let a = 0, b = l.length
  while (a < b) { const m = (a + b) >> 1; if (l[m].t < t) a = m + 1; else b = m }
  return a
}
export const slice = (l: Sample[], r: Range) => l.slice(lower(l, r.from), lower(l, r.to))

/** Segundos que a amostra i representa (até a próxima). */
const secs = (l: Sample[], i: number) => {
  const d = i + 1 < l.length ? l[i + 1].t - l[i].t : 0
  return d <= MAX_GAP ? d : 0
}
const mean = (v: number[]) => (v.length ? v.reduce((a, b) => a + b, 0) / v.length : null)

export type Bucket = { t: number; max: number | null; avg: number | null; cpu: number | null; ram: number | null; swap: number | null }

/** Divide o período em n fatias iguais; fatia sem amostra fica nula (vira falha na linha). */
export function buckets(l: Sample[], r: Range, n: number): Bucket[] {
  const step = (r.to - r.from) / n
  const acc = Array.from({ length: n }, () => ({ temp: [] as number[], cpu: [] as number[], ram: [] as number[], swap: [] as number[] }))
  for (const s of l) {
    const a = acc[Math.floor((s.t - r.from) / step)]
    if (!a) continue
    if (s.c > 0) a.temp.push(s.c)
    a.cpu.push(s.cpu); a.ram.push(s.ram); a.swap.push(s.swap)
  }
  return acc.map((a, i) => ({
    t: r.from + (i + 0.5) * step,
    max: a.temp.length ? a.temp.reduce((x, y) => Math.max(x, y)) : null,
    avg: mean(a.temp), cpu: mean(a.cpu), ram: mean(a.ram), swap: mean(a.swap),
  }))
}

/** Segundos de luz acesa por dia da semana (0 = domingo) e hora. */
export function lightHeat(l: Sample[]): number[][] {
  const h = Array.from({ length: 7 }, () => Array<number>(24).fill(0))
  l.forEach((s, i) => {
    if (!s.on) return
    const d = new Date(s.t * 1000)
    h[d.getDay()][d.getHours()] += secs(l, i)
  })
  return h
}

/** Tempo em primeiro plano por app, do mais usado para o menos. */
export function usage(l: Sample[]): { app: string; sec: number }[] {
  const m = new Map<string, number>()
  l.forEach((s, i) => { if (s.on && s.app) m.set(s.app, (m.get(s.app) ?? 0) + secs(l, i)) })
  return [...m].map(([app, sec]) => ({ app, sec })).filter((x) => x.sec > 0).sort((a, b) => b.sec - a.sec)
}

/** Tempo de luz acesa por pessoa que mexeu no painel; '' = ninguém logado mexeu. */
export function whoUsed(l: Sample[]): { user: string; sec: number }[] {
  const m = new Map<string, number>()
  l.forEach((s, i) => { if (s.on) m.set(s.u ?? '', (m.get(s.u ?? '') ?? 0) + secs(l, i)) })
  return [...m].map(([user, sec]) => ({ user, sec })).filter((x) => x.sec > 0).sort((a, b) => b.sec - a.sec)
}

/** Tempo de tela (luz acesa) por dia do período, no fuso do aparelho. No máximo 62 dias (os mais recentes). */
export function screenDays(l: Sample[], r: Range): { t: number; sec: number }[] {
  const out: { t: number; sec: number }[] = []
  const end = new Date(Math.max(r.from, r.to - 1) * 1000)
  for (let d = new Date(end.getFullYear(), end.getMonth(), end.getDate()); d.getTime() / 1000 + DAY > r.from && out.length < 62; d.setDate(d.getDate() - 1)) {
    out.unshift({ t: d.getTime() / 1000, sec: 0 })
  }
  const idx = new Map(out.map((x, i) => [dayLabel(x.t), i]))
  l.forEach((s, i) => {
    const k = s.on ? idx.get(dayLabel(s.t)) : undefined
    if (k !== undefined) out[k].sec += secs(l, i)
  })
  return out
}

/** Sessões de uso: trechos seguidos de luz acesa (falha maior que MAX_GAP ou luz apagada encerra). */
export function sessions(l: Sample[]): { from: number; to: number; users: string[] }[] {
  const out: { from: number; to: number; users: string[] }[] = []
  let cur: { from: number; to: number; users: string[] } | null = null
  for (let i = 0; i < l.length; i++) {
    const s = l[i]
    if (!s.on) { cur = null; continue }
    if (!cur || s.t - cur.to > MAX_GAP) { cur = { from: s.t, to: s.t, users: [] }; out.push(cur) }
    cur.to = s.t + secs(l, i)
    if (s.u && !cur.users.includes(s.u)) cur.users.push(s.u)
  }
  return out.filter((x) => x.to > x.from)
}

/** Quanto a temperatura muda depois de 1 h de vídeo seguido (pausa de até 5 min não quebra a sessão). */
export function heatAfterHour(l: Sample[]): { delta: number; n: number } | null {
  const v = l.filter((s) => s.play && s.c > 0)
  const deltas: number[] = []
  for (let a = 0; a < v.length;) {
    let b = a + 1
    while (b < v.length && v[b].t - v[b - 1].t <= 300) b++
    const run = v.slice(a, b), t0 = v[a].t
    const start = mean(run.filter((s) => s.t - t0 <= 300).map((s) => s.c))
    const later = mean(run.filter((s) => Math.abs(s.t - t0 - HOUR) <= 300).map((s) => s.c))
    if (start !== null && later !== null && run[run.length - 1].t - t0 >= HOUR) deltas.push(later - start)
    a = b
  }
  const delta = mean(deltas)
  return delta === null ? null : { delta, n: deltas.length }
}

/** Quanto a RAM livre cai quando cada app abre: 5 min antes x 5 min depois. Só com 3 aberturas ou mais. */
export function ramDrops(l: Sample[]): { app: string; drop: number; n: number }[] {
  const m = new Map<string, number[]>()
  for (let i = 1; i < l.length; i++) {
    const s = l[i], p = l[i - 1]
    if (!s.on || !s.app || s.app === p.app || s.t - p.t > MAX_GAP) continue
    const before: number[] = [], after: number[] = []
    for (let k = i - 1; k >= 0 && s.t - l[k].t <= 300; k--) before.push(l[k].ram)
    for (let k = i; k < l.length && l[k].t - s.t <= 300 && l[k].app === s.app; k++) after.push(l[k].ram)
    m.set(s.app, [...(m.get(s.app) ?? []), mean(before)! - mean(after)!])
  }
  return [...m].map(([app, d]) => ({ app, drop: mean(d)!, n: d.length }))
    .filter((x) => x.n >= 3 && x.drop >= 5).sort((a, b) => b.drop - a.drop)
}

// ---- Desenho ----
/** Linha em SVG (caixa w x h) com falha onde não há dado; ponto isolado vira um traço de tamanho zero (bolinha). */
export function linePath(vals: (number | null)[], w: number, h: number, min: number, max: number): string {
  const span = max - min || 1
  let out = '', prev = false
  vals.forEach((v, i) => {
    if (v === null) { prev = false; return }
    const xy = `${(((i + 0.5) / vals.length) * w).toFixed(1)},${(h - ((Math.min(max, Math.max(min, v)) - min) / span) * h).toFixed(1)}`
    out += prev ? `L${xy}` : `M${xy}L${xy}`
    prev = true
  })
  return out
}

/** Escala com números redondos que cobre [lo, hi]. */
export function scale(lo: number, hi: number): { min: number; max: number; ticks: number[] } {
  const raw = Math.max(1, hi - lo) / 4
  const p = 10 ** Math.floor(Math.log10(raw))
  const step = Math.max(1, [1, 2, 5, 10].map((k) => k * p).find((s) => s >= raw)!)
  const min = Math.floor(lo / step) * step, max = Math.max(min + step, Math.ceil(hi / step) * step)
  return { min, max, ticks: Array.from({ length: Math.round((max - min) / step) + 1 }, (_, i) => min + i * step) }
}

const two = (n: number) => String(n).padStart(2, '0')
export const dayLabel = (t: number) => { const d = new Date(t * 1000); return `${two(d.getDate())}/${two(d.getMonth() + 1)}` }
export const timeLabel = (t: number) => { const d = new Date(t * 1000); return `${two(d.getHours())}:${two(d.getMinutes())}` }

const STEPS = [2, 5, 10, 15, 30, 60, 120, 180, 360, 720, 1440, 2880, 5760, 10080, 20160, 43200, 144000].map((m) => m * 60)
/** Até 6 marcas de tempo em horas cheias ou dias, no fuso do aparelho. */
export function timeTicks(r: Range): { t: number; label: string }[] {
  const step = STEPS.find((s) => (r.to - r.from) / s <= 5) ?? DAY * 200
  const d = new Date(r.from * 1000)
  const out = []
  for (let t = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime() / 1000; t <= r.to; t += step) {
    if (t >= r.from) out.push({ t, label: step >= DAY || timeLabel(t) === '00:00' ? dayLabel(t) : timeLabel(t) })
  }
  return out
}

// ---- Exportar e importar ----
const COLS = ['data', 't', 'temperatura_c', 'cpu_pct', 'ram_livre_mb', 'swap_usada_mb', 'luz_acesa', 'tocando', 'app', 'usuario']

export function toCSV(l: Sample[]): string {
  const rows = l.map((s) => [new Date(s.t * 1000).toISOString(), s.t, s.c || '', s.cpu, s.ram, s.swap, +s.on, +s.play, s.app ?? '', s.u ?? ''].join(','))
  return [COLS.join(','), ...rows].join('\n') + '\n'
}

const KIND = 'exorcist-beam-telemetria'
export const toJSON = (l: Sample[]) => JSON.stringify({ kind: KIND, version: 1, samples: l })

/** Lê um JSON exportado por este painel. O arquivo pode ter sido editado: só passa o que faz sentido. */
export function fromJSON(text: string): Sample[] {
  let d: { kind?: string; samples?: unknown } | null = null
  try { d = JSON.parse(text) } catch { /* cai no erro abaixo */ }
  if (d?.kind !== KIND || !Array.isArray(d.samples)) throw new Error('Este arquivo não é um histórico exportado em JSON pelo painel')
  const num = (v: unknown, max: number) => (typeof v === 'number' && Number.isFinite(v) ? Math.min(max, Math.max(0, v)) : 0)
  return (d.samples as Partial<Record<keyof Sample, unknown>>[])
    .filter((s) => s && Number.isInteger(s.t) && (s.t as number) > 0 && (s.t as number) < 1e11)
    .map((s) => ({
      t: s.t as number, c: num(s.c, 200), cpu: num(s.cpu, 100), ram: num(s.ram, 65535), swap: num(s.swap, 65535),
      on: s.on === true, play: s.play === true,
      ...(typeof s.app === 'string' && /^[\w.]{1,150}$/.test(s.app) ? { app: s.app } : {}),
      ...(typeof s.u === 'string' && s.u.length > 0 && s.u.length <= 64 && !/[\x00-\x1f,]/.test(s.u) ? { u: s.u } : {}),
    }))
}
