/** Regras de movimento da Fuga pelo Bairro (as mesmas do agente), para destacar casas no celular. */
export type Cell = [number, number]

export const isOpen = (n: number, walls: Cell[], [x, y]: Cell) =>
  x >= 0 && y >= 0 && x < n && y < n && !walls.some((w) => w[0] === x && w[1] === y)

/** Casas alcançáveis a partir de from em até steps passos (sem atravessar prédios). */
export function reachable(n: number, walls: Cell[], from: Cell, steps: number): Set<string> {
  const seen = new Set([from.join(',')])
  let front: Cell[] = [from]
  for (let s = 0; s < steps; s++) {
    const next: Cell[] = []
    for (const [x, y] of front) {
      for (const [dx, dy] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
        const c: Cell = [x + dx, y + dy]
        if (isOpen(n, walls, c) && !seen.has(c.join(','))) { seen.add(c.join(',')); next.push(c) }
      }
    }
    front = next
  }
  return seen
}

/** Turnos até o ladrão aparecer de novo no telão. */
export const untilReveal = (turn: number, every: number) => (every - (turn % every)) % every || every
