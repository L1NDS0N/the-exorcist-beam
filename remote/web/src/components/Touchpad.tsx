import { gestureFor } from '../lib/keymap'
import { press } from '../lib/store'
import { Icon } from './Icon'

/** Superficie de gestos: deslizar = direcao, toque = OK, 2 dedos = voltar, segurar = menu. */
export function Touchpad() {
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
