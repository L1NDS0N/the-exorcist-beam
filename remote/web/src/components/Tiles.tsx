import { Show } from 'solid-js'
import { refreshState, samples, setStatsOpen, state, statsOpen } from '../lib/store'
import { Spark } from './Spark'
import { duration } from '../lib/format'
import { Icon } from './Icon'

export const showStats = (v: boolean) => {
  setStatsOpen(v)
  if (v) refreshState({ stats: true })
}

/** Abre/fecha as estatisticas em todas as telas (fechadas = o projetor nao mede nada). */
export function StatsToggle() {
  const toggle = () => showStats(!statsOpen())
  return (
    <button class="stats-toggle" data-tip={statsOpen() ? undefined : 'Temperatura, processador e memória. Fechado, o projetor não mede nada.'} aria-expanded={String(statsOpen()) as 'true' | 'false'} onClick={toggle} data-testid="stats-toggle">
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
        <div class="tile amber" data-testid="tile-temp"><span>Temperatura</span><strong>{temp() ?? '—'}°</strong>
          <Spark label="Temperatura recente" min={40} max={95} lines={[{ vals: samples().map((x) => x.temp), cls: 'l1' }]} /></div>
        <div class="tile teal" data-testid="tile-ram"><span>CPU / RAM</span>
          <strong><b class="cpu">{state()?.cpu != null ? Math.round(state()!.cpu) : '—'}%</b> / {samples().at(-1)?.ram ?? '—'}%</strong>
          <Spark label="CPU e RAM recentes" min={0} max={100} lines={[{ vals: samples().map((x) => x.cpu), cls: 'l2' }, { vals: samples().map((x) => x.ram), cls: 'l1' }]} />
          <small>{state()?.mem?.availableMB ?? '—'} MB livres</small></div>
        <div class="tile pink"><span>Ligado há</span><strong>{state()?.uptimeSec ? duration(state()!.uptimeSec) : '—'}</strong></div>
      </div>
      <StatsToggle />
    </Show>
  )
}
