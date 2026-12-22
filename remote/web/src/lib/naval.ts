/** Batalha naval: tipos do estado e contas da grade (as regras ficam no projetor). */

export type Ship = { x: number; y: number; len: number; v?: boolean }
export type Aim = { t: string; x: number; y: number }
export type Shot = Aim & { by: string; res: 'agua' | 'fogo' | 'afundou' }
export type Pt = [number, number]
export type BoardView = {
  id: string
  /** Uma letra por casa: "." nada, "o" água, "x" fogo, "#" navio afundado. */
  grid: string
  afloat: number
  ready: boolean
  out: boolean
  aimed?: boolean
  /** Todos contra todos: cantos do setor [borda a, borda b, miolo b, miolo a], raio 1. */
  corners?: [Pt, Pt, Pt, Pt]
}
export type NavalView = {
  mode: 'duelo' | 'todos'
  phase: 'place' | 'battle'
  w: number
  h: number
  fleet: number[]
  boards: BoardView[]
  turn?: string
  round: number
  last?: Shot[]
  /** Só a própria frota. */
  mine?: Ship[]
  aim?: Aim
}

export const cells = (s: Ship): Pt[] => Array.from({ length: s.len }, (_, i) => (s.v ? [s.x, s.y + i] : [s.x + i, s.y]))

/** Casas ocupadas por outros navios (menos o de índice skip). */
export function occupied(ships: Ship[], skip = -1): Set<string> {
  const out = new Set<string>()
  ships.forEach((s, i) => { if (i !== skip) for (const [x, y] of cells(s)) out.add(`${x},${y}`) })
  return out
}

/** O navio cabe na grade sem ficar em cima de outro? */
export function fits(s: Ship, w: number, h: number, taken: Set<string>): boolean {
  return cells(s).every(([x, y]) => x >= 0 && y >= 0 && x < w && y < h && !taken.has(`${x},${y}`))
}

/** Frota aleatória válida (mesma regra do projetor: encostar pode, sobrepor não). */
export function randomFleet(fleet: number[], w: number, h: number, rnd = Math.random): Ship[] {
  for (;;) {
    const out: Ship[] = []
    for (const len of fleet) {
      for (let i = 0; i < 200; i++) {
        const v = rnd() < 0.5
        const s: Ship = { len, v, x: Math.floor(rnd() * (v ? w : w - len + 1)), y: Math.floor(rnd() * (v ? h - len + 1 : h)) }
        if (fits(s, w, h, occupied(out))) { out.push(s); break }
      }
    }
    if (out.length === fleet.length) return out
  }
}

/** Gira o navio na proa; se não couber, tenta recuar até caber. null = não tem como. */
export function rotate(ships: Ship[], i: number, w: number, h: number): Ship | null {
  const s = ships[i]
  const taken = occupied(ships, i)
  for (let back = 0; back < s.len; back++) {
    const r: Ship = { ...s, v: !s.v, x: s.v ? s.x - back : s.x, y: s.v ? s.y : s.y - back }
    if (fits(r, w, h, taken)) return r
  }
  return null
}

const lerp = (a: Pt, b: Pt, t: number): Pt => [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t]

/** Ponto (u,v) do setor: u ao longo da borda (0..1), v da borda (0) ao miolo (1). */
export function sectorPoint(c: [Pt, Pt, Pt, Pt], u: number, v: number): Pt {
  return lerp(lerp(c[0], c[1], u), lerp(c[3], c[2], u), v)
}

/** Quadrilátero da casa (x,y) de um setor w x h, como "points" de um <polygon>. */
export function cellQuad(c: [Pt, Pt, Pt, Pt], w: number, h: number, x: number, y: number): Pt[] {
  return [[x, y], [x + 1, y], [x + 1, y + 1], [x, y + 1]].map(([a, b]) => sectorPoint(c, a / w, b / h))
}

export const pts = (list: Pt[]) => list.map((p) => `${p[0].toFixed(4)},${p[1].toFixed(4)}`).join(' ')
