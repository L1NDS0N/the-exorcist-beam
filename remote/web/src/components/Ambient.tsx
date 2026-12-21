import { ambientOn, palette } from '../lib/store'
import { forBackground, rgb } from '../lib/palette'

const neutral = ['#1d1d26', '#161620', '#1a1a22']

/** Fundo com manchas desfocadas nas cores do print atual. */
export function Ambient() {
  const col = (i: number) => {
    const p = palette()
    return ambientOn() && p ? rgb(forBackground(p[i])) : neutral[i]
  }
  return (
    <div class="ambient" aria-hidden="true">
      <div class="blob" style={{ background: col(0) }} />
      <div class="blob" style={{ background: col(1) }} />
      <div class="blob" style={{ background: col(2) }} />
    </div>
  )
}
