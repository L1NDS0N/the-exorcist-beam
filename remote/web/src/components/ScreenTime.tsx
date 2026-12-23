import { For, Show, createMemo, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { duration } from '../lib/format'
import { dayLabel, screenDays, sessions, whoUsed, type Range, type Sample } from '../lib/telemetry'

const W = 320, H = 110
const COLOR = '#338ced'

/** Tempo de tela por dia em barras SVG, com quantas sessões houve no período. */
export function ScreenTime(p: { list: Sample[]; range: Range }) {
  const days = createMemo(() => screenDays(p.list, p.range))
  const ses = createMemo(() => sessions(p.list))
  const [at, setAt] = createSignal<number | null>(null)
  const top = () => Math.max(60, ...days().map((d) => d.sec))
  const total = () => days().reduce((a, d) => a + d.sec, 0)
  const bw = () => W / Math.max(1, days().length)
  const say = (i: number) => `${dayLabel(days()[i].t)}: ${duration(days()[i].sec)}`
  return (
    <section class="card" data-testid="screen-time">
      <CardHead title="Tempo de tela" info="Tempo de luz acesa por dia. Uma sessão é um trecho seguido de luz acesa. Toque numa barra para ver o valor." />
      <p class="hint" style={{ margin: 0 }} role="status">
        {at() !== null ? say(at()!) : `Total ${duration(total())} em ${ses().length} ${ses().length === 1 ? 'sessão' : 'sessões'}`}
      </p>
      <svg viewBox={`0 0 ${W} ${H + 14}`} width="100%" role="img" aria-label={`Tempo de tela: total ${duration(total())}`} onPointerLeave={() => setAt(null)}>
        <For each={days()}>
          {(d, i) => {
            const h = () => (d.sec / top()) * H
            return (
              <g onPointerEnter={() => setAt(i())} onPointerDown={() => setAt(i())}>
                <rect x={i() * bw()} y={0} width={bw()} height={H} fill="transparent" />
                <rect x={i() * bw() + bw() * 0.15} y={H - h()} width={bw() * 0.7} height={Math.max(h(), d.sec ? 1 : 0)} rx={2} fill={COLOR} opacity={at() === null || at() === i() ? 1 : 0.5} />
                <Show when={days().length <= 8 || i() % Math.ceil(days().length / 6) === 0}>
                  <text x={i() * bw() + bw() / 2} y={H + 11} font-size="9" text-anchor="middle" fill="currentColor" opacity="0.7">{dayLabel(d.t)}</text>
                </Show>
              </g>
            )
          }}
        </For>
      </svg>
    </section>
  )
}

/** Quem estava mexendo no painel enquanto a luz estava acesa. */
export function WhoUsed(p: { list: Sample[] }) {
  const rows = createMemo(() => whoUsed(p.list))
  return (
    <BarCard testid="who-used" title="Quem usou" info="Tempo de luz acesa com alguém mexendo no painel nos 10 minutos anteriores. Sem login recente é o uso só pelo controle remoto."
      empty="Nenhum uso com a luz acesa neste período."
      rows={rows().map((r) => ({ name: r.user || 'Sem login recente', sec: r.sec, color: r.user ? '#9887ef' : 'var(--surface-3)' }))} />
  )
}

/** Card de barras horizontais por tempo (quem usou, uso por app…). */
export function BarCard(p: { testid: string; title: string; info: string; empty: string; rows: { name: string; sec: number; color: string }[] }) {
  const top = () => Math.max(1, ...p.rows.map((r) => r.sec))
  return (
    <section class="card" data-testid={p.testid}>
      <CardHead title={p.title} info={p.info} />
      <For each={p.rows} fallback={<p class="muted" style={{ margin: 0 }}>{p.empty}</p>}>
        {(r) => (
          <div>
            <div class="kv"><span>{r.name}</span><span>{duration(r.sec)}</span></div>
            <div class="bar"><i style={{ width: `${(100 * r.sec) / top()}%`, background: r.color }} /></div>
          </div>
        )}
      </For>
    </section>
  )
}
