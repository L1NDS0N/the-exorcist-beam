import { For, Match, Show, Switch, createSignal, lazy, onCleanup } from 'solid-js'
import { api, type Day, type Proc } from '../lib/api'
import { me } from '../lib/auth'
import { Chunk } from '../components/Lazy'
import { state, statsOpen } from '../lib/store'
import { StatsToggle } from '../components/Tiles'
import { duration } from '../lib/format'
import { Tabs, useTab, type TabItem } from '../components/Tabs'
import { Logs } from './Logs'
import { KillButton } from '../components/KillButton'

const Bar = (p: { pct: number; color: string }) => (
  <div class="bar"><i style={{ width: `${Math.min(100, Math.max(0, p.pct))}%`, background: p.color }} /></div>
)

const History = lazy(() => import('./History'), { export: 'History' })
type Tab = 'stats' | 'history' | 'logs'

/** Monitor: desempenho e, para admin, o histórico gravado (#14) e os logs do sistema. */
export function Monitor() {
  const items = (): TabItem<Tab>[] => (me()?.role === 'admin' ? [['stats', 'Desempenho'], ['history', 'Histórico'], ['logs', 'Logs']] : [['stats', 'Desempenho']])
  const [tab, go] = useTab<Tab>('hy300.monitorTab', items)
  return (
    <>
      <Tabs label="Seção do monitor" items={items()} value={tab()} onPick={go} />
      <Switch fallback={<Performance />}>
        <Match when={tab() === 'history'}><Chunk><History /></Chunk></Match>
        <Match when={tab() === 'logs'}><Logs /></Match>
      </Switch>
    </>
  )
}

function Performance() {
  return (
    <Show when={statsOpen()} fallback={<div class="card"><h2>Monitor</h2><p class="hint" style={{ margin: 0 }}>Para deixar o projetor mais leve, nada é medido até você abrir.</p><StatsToggle /></div>}>
      <StatsToggle />
      <MonitorOpen />
    </Show>
  )
}

function MonitorOpen() {
  const [procs, setProcs] = createSignal<Proc[]>([])
  const [days, setDays] = createSignal<Day[]>([])
  const load = () => {
    api.procs().then((p) => setProcs(p)).catch(() => {})
    api.stats(7).then((d) => setDays(d)).catch(() => {})
  }
  load()
  const t = window.setInterval(() => { if (document.visibilityState === 'visible') load() }, 5000)
  onCleanup(() => clearInterval(t))

  const mem = () => state()?.mem
  const usedPct = () => (mem() ? 100 * (1 - mem()!.availableMB / mem()!.totalMB) : 0)
  const maxLight = () => Math.max(3600, ...days().map((d) => d.lightSec))
  const maxRSS = () => Math.max(1, ...procs().map((p) => p.rssMB))

  return (
    <div class="stat-grid">
      <section class="card">
        <h2>Temperatura</h2>
        <For each={state()?.thermal ?? []}>
          {(z) => (
            <>
              <div class="kv"><span>{z.name}</span><span>{z.celsius.toFixed(1)} °C</span></div>
              <Bar pct={(z.celsius - 30) * 1.6} color={z.celsius >= 85 ? '#F09595' : 'var(--amber-bg)'} />
            </>
          )}
        </For>
      </section>
      <section class="card">
        <h2>Processador e memória</h2>
        <div class="kv"><span>CPU</span><span>{Math.round(state()?.cpu ?? 0)}%</span></div>
        <Bar pct={state()?.cpu ?? 0} color="var(--blue-bg)" />
        <div class="kv"><span>RAM</span><span>{mem() ? `${mem()!.totalMB - mem()!.availableMB} de ${mem()!.totalMB} MB` : '—'}</span></div>
        <Bar pct={usedPct()} color="var(--teal-bg)" />
        <div class="kv"><span>Swap (zram)</span><span>{mem() ? `${mem()!.swapUsedMB} de ${mem()!.swapTotalMB} MB` : '—'}</span></div>
        <div class="kv"><span>Ligado há</span><span>{state() ? duration(state()!.uptimeSec) : '—'}</span></div>
      </section>
      <section class="card">
        <h2>RAM por app</h2>
        <For each={procs()} fallback={<span class="muted">Carregando…</span>}>
          {(p) => (
            <>
              <div class="kv"><span>{p.name}</span><span class="proc-end">{Math.round(p.rssMB)} MB<Show when={me()?.role === 'admin'}><KillButton proc={p} kill={api.killProc} done={load} /></Show></span></div>
              <Bar pct={(100 * p.rssMB) / maxRSS()} color="var(--lilac-bg)" />
            </>
          )}
        </For>
      </section>
      <section class="card">
        <h2>Luz acesa por dia</h2>
        <div class="chart" role="img" aria-label="Horas de luz acesa nos ultimos dias">
          <For each={days()} fallback={<span class="muted">Sem histórico. Ative "Histórico de luz acesa" em Config, aba Projetor, para acompanhar as horas por dia.</span>}>
            {(d) => (
              <div>
                <span>{duration(d.lightSec)}</span>
                <i style={{ height: `${(100 * d.lightSec) / maxLight()}%` }} />
                <span>{d.date.slice(8)}/{d.date.slice(5, 7)}</span>
              </div>
            )}
          </For>
        </div>
      </section>
    </div>
  )
}
