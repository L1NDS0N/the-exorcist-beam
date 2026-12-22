import type { RemoteKey } from './keymap'

/** Aceleracao do ponteiro: devagar = preciso, rapido = atravessa a tela. dt em ms. */
export function accel(dx: number, dy: number, dt: number, gain = 1.6): [number, number] {
  const v = Math.hypot(dx, dy) / Math.max(dt, 1) // px/ms
  const f = gain * Math.min(4, 1 + Math.max(0, v - 0.25) * 1.8)
  return [dx * f, dy * f]
}

/** Converte deslocamento vertical de dois dedos/roda em entalhes da roda (acumula o resto). */
export function wheelSteps(acc: number, dy: number, step = 40): { steps: number; rest: number } {
  const t = acc + dy
  const steps = Math.trunc(t / step)
  return { steps: -steps, rest: t - steps * step } // arrastar para cima = rolar para baixo (como touchpad)
}

export type KeyAction = { key: RemoteKey } | { text: string } | null

/** Tecla do PC -> acao no projetor, quando o espelho tem foco. Nunca gera energia/suspender. */
export function mirrorKey(e: { key: string; ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean }): KeyAction {
  if (e.ctrlKey || e.metaKey || e.altKey) return null
  const map: Record<string, RemoteKey> = {
    ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right',
    Enter: 'enter', Backspace: 'del', Escape: 'back', Tab: 'tab',
  }
  if (map[e.key]) return { key: map[e.key] }
  if ([...e.key].length === 1) return { text: e.key }
  return null
}

/** Junta movimentos e envia no maximo um POST por vez (baixa latencia sem inundar o projetor). */
export function createMouseSender(post: (b: object) => Promise<unknown> = defaultPost) {
  let dx = 0, dy = 0, wheel = 0, busy = false
  const flush = async () => {
    if (busy || (!dx && !dy && !wheel)) return
    const b = { dx: Math.round(dx), dy: Math.round(dy), wheel }
    dx -= b.dx; dy -= b.dy; wheel = 0
    busy = true
    try { await post(b) } catch { /* proximo pacote tenta de novo */ } finally { busy = false; flush() }
  }
  return {
    move(x: number, y: number) { dx += x; dy += y; flush() },
    scroll(n: number) { wheel += n; flush() },
    click(button: 'left' | 'right' | 'middle') { void post({ click: button }).catch(() => {}) },
  }
}

const defaultPost = (b: object) => fetch('/api/input/mouse', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b) })
  .then((r) => { if (!r.ok) throw new Error(String(r.status)) })
