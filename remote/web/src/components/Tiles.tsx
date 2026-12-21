import { Show } from 'solid-js'
import { refreshState, setStatsOpen, state, statsOpen } from '../lib/store'
import { duration } from '../lib/format'
import { Icon } from './Icon'

/** Abre/fecha as estatisticas em todas as telas (fechadas = o projetor nao mede nada). */
export function StatsToggle() {
  const toggle = () => {
    const v = !statsOpen()
    setStatsOpen(v)
    if (v) refreshState({ stats: true })
  }
  return (
    <button class="stats-toggle" aria-expanded={String(statsOpen()) as 'true' | 'false'} onClick={toggle} data-testid="stats-toggle">
      <Icon name="activity" /> {statsOpen() ? 'Ocultar estatísticas' : 'Estatísticas'}
    </button>
  )
}

/** Blocos pastel: cada cor e sempre a mesma informacao. */
export function Tiles() {
  const temp = () => {
    const z = state()?.thermal ?? []
    return z.length ? Math.round(Math.max(...z.map((x) => x.celsius))) : null
  }
  return (
    <Show when={statsOpen()} fallback={<StatsToggle />}>
      <div class="tiles">
        <div class="tile amber" data-testid="tile-temp"><span>Temperatura</span><strong>{temp() ?? '—'}°</strong></div>
        <div class="tile teal" data-testid="tile-ram"><span>RAM livre</span><strong>{state()?.mem?.availableMB ?? '—'}M</strong></div>
        <div class="tile pink"><span>Ligado há</span><strong>{state()?.uptimeSec ? duration(state()!.uptimeSec) : '—'}</strong></div>
      </div>
      <StatsToggle />
    </Show>
  )
}
