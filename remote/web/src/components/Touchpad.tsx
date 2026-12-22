import { Show, createSignal } from 'solid-js'
import { gestureFor } from '../lib/keymap'
import { accel, createMouseSender, wheelSteps } from '../lib/mouse'
import { press } from '../lib/store'
import { Icon } from './Icon'

type Mode = 'arrows' | 'mouse'

/** Touchpad do Controle: "Setas" (gestos viram direcoes) ou "Mouse" (seta do Android). */
export function Touchpad() {
  const [mode, setModeRaw] = createSignal<Mode>((localStorage.getItem('hy300.padMode') as Mode) || 'arrows')
  const setMode = (m: Mode) => { localStorage.setItem('hy300.padMode', m); setModeRaw(m) }
  return (
    <>
      <div class="seg" role="group" aria-label="Modo do touchpad">
        <button aria-pressed={String(mode() === 'arrows') as 'true' | 'false'} onClick={() => setMode('arrows')}>Setas</button>
        <button aria-pressed={String(mode() === 'mouse') as 'true' | 'false'} onClick={() => setMode('mouse')}>Mouse</button>
      </div>
      <Show when={mode() === 'mouse'} fallback={<ArrowPad />}><MousePad /></Show>
    </>
  )
}

/** Superficie de gestos: deslizar = direcao, toque = OK, 2 dedos = voltar, segurar = menu. */
function ArrowPad() {
  let sx = 0, sy = 0, fingers = 0, maxFingers = 0, long: number | undefined, fired = false
  const down = (e: PointerEvent) => {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    fingers++
    maxFingers = Math.max(maxFingers, fingers)
    if (fingers === 1) {
      sx = e.clientX; sy = e.clientY; fired = false
      long = window.setTimeout(() => { fired = true; press('menu') }, 600)
    }
  }
  const move = (e: PointerEvent) => {
    if (Math.hypot(e.clientX - sx, e.clientY - sy) > 12) clearTimeout(long)
  }
  const up = (e: PointerEvent) => {
    fingers = Math.max(0, fingers - 1)
    clearTimeout(long)
    if (fingers > 0) return
    const two = maxFingers >= 2
    maxFingers = 0
    if (fired) return
    if (two) return void press('back')
    const g = gestureFor(e.clientX - sx, e.clientY - sy)
    press(g ?? 'ok')
  }
  return (
    <div class="pad" data-testid="touchpad" onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up}>
      <Icon name="finger" />
      <span>Deslize para navegar</span>
      <span>Toque = OK · 2 dedos = voltar · segure = menu</span>
    </div>
  )
}

/** Mouse: 1 dedo move a seta (com aceleracao), toque = clique, 2 dedos: toque = voltar, arraste = rolar. */
function MousePad() {
  const send = createMouseSender()
  const pts = new Map<number, { x: number; y: number; t: number }>()
  let maxFingers = 0, travel = 0, t0 = 0, wheelAcc = 0
  const down = (e: PointerEvent) => {
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    if (pts.size === 0) { maxFingers = 0; travel = 0; t0 = performance.now(); wheelAcc = 0 }
    pts.set(e.pointerId, { x: e.clientX, y: e.clientY, t: e.timeStamp })
    maxFingers = Math.max(maxFingers, pts.size)
  }
  const move = (e: PointerEvent) => {
    const p = pts.get(e.pointerId)
    if (!p) return
    const dx = e.clientX - p.x, dy = e.clientY - p.y, dt = e.timeStamp - p.t
    pts.set(e.pointerId, { x: e.clientX, y: e.clientY, t: e.timeStamp })
    travel += Math.hypot(dx, dy)
    if (pts.size >= 2) {
      if (e.pointerId !== pts.keys().next().value) return // um dedo comanda a rolagem
      const w = wheelSteps(wheelAcc, dy)
      wheelAcc = w.rest
      if (w.steps) send.scroll(w.steps)
    } else if (maxFingers === 1) {
      const [ax, ay] = accel(dx, dy, dt)
      send.move(ax, ay)
    }
  }
  const up = (e: PointerEvent) => {
    if (!pts.delete(e.pointerId) || pts.size > 0) return
    const tap = travel < 10 && performance.now() - t0 < 300
    if (!tap) return
    navigator.vibrate?.(8)
    send.click(maxFingers >= 2 ? 'right' : 'left') // direito = voltar
  }
  return (
    <div class="pad" data-testid="touchpad-mouse" onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up}>
      <Icon name="finger" />
      <span>Deslize para mover a seta</span>
      <span>Toque = clique · 2 dedos: toque = voltar, arraste = rolar</span>
    </div>
  )
}
