import { state } from '../lib/store'
import { duration } from '../lib/format'

/** Blocos pastel: cada cor e sempre a mesma informacao. */
export function Tiles() {
  const temp = () => {
    const z = state()?.thermal ?? []
    return z.length ? Math.round(Math.max(...z.map((x) => x.celsius))) : null
  }
  return (
    <div class="tiles">
      <div class="tile amber" data-testid="tile-temp"><span>Temperatura</span><strong>{temp() ?? '—'}°</strong></div>
      <div class="tile teal" data-testid="tile-ram"><span>RAM livre</span><strong>{state()?.mem.availableMB ?? '—'}M</strong></div>
      <div class="tile pink"><span>Ligado há</span><strong>{state() ? duration(state()!.uptimeSec) : '—'}</strong></div>
    </div>
  )
}
