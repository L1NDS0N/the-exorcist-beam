/**
 * Desenhos dos jogos de rabisco (Rabisca e Chuta, Telefone Rabiscado). Mesmo formato
 * do agente (games/sketch.go): quadro quadrado de 0 a 1000, tracos com cor (indice
 * da paleta), espessura 1 a 3 e pontos x,y,x,y... O navegador simplifica antes de
 * mandar, para o projetor so repassar poucos bytes.
 */
export type Stroke = { c: number; w: number; p: number[] }

export const SIDE = 1000
/** Mesmos limites do agente. */
export const MAX_POINTS = 2500
export const PALETTE = ['#111111', '#e03131', '#f08c00', '#ffd43b', '#2f9e44', '#1c7ed6', '#9c36b5', '#ffffff'] as const
export const WIDTHS = [0, 6, 14, 30] as const

const distToSeg = (px: number, py: number, ax: number, ay: number, bx: number, by: number) => {
  const dx = bx - ax, dy = by - ay
  const len = dx * dx + dy * dy
  const t = len ? Math.max(0, Math.min(1, ((px - ax) * dx + (py - ay) * dy) / len)) : 0
  return Math.hypot(px - (ax + t * dx), py - (ay + t * dy))
}

/** Ramer-Douglas-Peucker em x,y,x,y...: tira pontos que quase não mudam o traço. */
export function simplify(p: number[], tol = 4): number[] {
  const n = p.length / 2
  if (n <= 2) return p.slice()
  const keep = new Uint8Array(n)
  keep[0] = keep[n - 1] = 1
  const stack: [number, number][] = [[0, n - 1]]
  while (stack.length) {
    const [a, b] = stack.pop()!
    let best = 0, at = -1
    for (let i = a + 1; i < b; i++) {
      const d = distToSeg(p[2 * i], p[2 * i + 1], p[2 * a], p[2 * a + 1], p[2 * b], p[2 * b + 1])
      if (d > best) { best = d; at = i }
    }
    if (at >= 0 && best > tol) { keep[at] = 1; stack.push([a, at], [at, b]) }
  }
  const out: number[] = []
  for (let i = 0; i < n; i++) if (keep[i]) out.push(p[2 * i], p[2 * i + 1])
  return out
}

/** Ponto do evento (pixels do canvas) para a grade 0..1000, inteiro e dentro do quadro. */
export const toGrid = (x: number, y: number, w: number, h: number): [number, number] => [
  Math.max(0, Math.min(SIDE, Math.round((x / w) * SIDE))),
  Math.max(0, Math.min(SIDE, Math.round((y / h) * SIDE))),
]

export const points = (list: Stroke[]) => list.reduce((n, s) => n + s.p.length / 2, 0)

/** Desenha os traços num canvas (fundo branco de papel). */
export function paint(ctx: CanvasRenderingContext2D, list: Stroke[] | undefined, size: number) {
  ctx.fillStyle = '#fffdf6'
  ctx.fillRect(0, 0, size, size)
  ctx.lineCap = ctx.lineJoin = 'round'
  const k = size / SIDE
  for (const s of list ?? []) {
    ctx.strokeStyle = PALETTE[s.c] ?? PALETTE[0]
    ctx.lineWidth = Math.max(1, (WIDTHS[s.w] ?? 6) * k)
    ctx.beginPath()
    ctx.moveTo(s.p[0] * k, s.p[1] * k)
    if (s.p.length === 2) ctx.lineTo(s.p[0] * k + 0.01, s.p[1] * k)
    for (let i = 2; i < s.p.length; i += 2) ctx.lineTo(s.p[i] * k, s.p[i + 1] * k)
    ctx.stroke()
  }
}

/**
 * Junta os pontos de um traço em andamento e solta pedaços no máximo a cada `every` ms
 * (o primeiro pedaço marca traço novo). O último ponto de um pedaço repete no começo
 * do próximo só no desenho local; ao agente vai cada ponto uma vez.
 */
export class Throttle {
  private buf: number[] = []
  private fresh = true
  private last = -Infinity
  private send: (chunk: number[], fresh: boolean) => void
  private every: number
  private now: () => number
  constructor(send: (chunk: number[], fresh: boolean) => void, every = 200, now = () => Date.now()) {
    this.send = send; this.every = every; this.now = now
  }
  start() { this.buf = []; this.fresh = true; this.last = -Infinity }
  add(x: number, y: number) {
    const n = this.buf.length
    if (n && this.buf[n - 2] === x && this.buf[n - 1] === y) return
    this.buf.push(x, y)
    if (this.now() - this.last >= this.every) this.flush()
  }
  flush() {
    if (!this.buf.length) return
    const chunk = simplify(this.buf)
    this.send(chunk, this.fresh)
    this.fresh = false
    this.buf = []
    this.last = this.now()
  }
}
