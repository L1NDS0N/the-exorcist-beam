import { For, Show, createMemo, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { dayLabel, linePath, pan, scale, timeLabel, timeTicks, zoom, type Range } from '../lib/telemetry'

export type Line = { label: string; color: string; vals: (number | null)[] }
type P = {
  title: string
  info: string
  unit: string
  lines: Line[]
  /** Escala: sempre inclui estes valores (ex.: 0). */
  include: number[]
  limit?: { value: number; label: string }
  range: Range
  setRange: (r: Range) => void
  testid?: string
}
const W = 300, H = 100

/** Linhas no tempo em SVG. Arrastar move o período; pinça ou Ctrl + roda aproxima; setas leem ponto a ponto. */
export function TimeChart(p: P) {
  const [hover, setHover] = createSignal<number | null>(null)
  const lines = createMemo(() => p.lines)
  const n = () => lines()[0].vals.length
  const sc = createMemo(() => {
    const v = [...p.include, ...lines().flatMap((l) => l.vals.filter((x): x is number => x !== null))]
    return v.length ? scale(Math.min(...v), Math.max(...v)) : scale(0, 1)
  })
  const yPct = (v: number) => 100 - ((v - sc().min) / (sc().max - sc().min)) * 100
  const xPct = (t: number) => ((t - p.range.from) / (p.range.to - p.range.from)) * 100
  const timeAt = (i: number) => p.range.from + ((i + 0.5) / n()) * (p.range.to - p.range.from)
  const fmt = (v: number | null) => (v === null ? '—' : `${v.toLocaleString('pt-BR', { maximumFractionDigits: 1 })} ${p.unit}`)
  const filled = (i: number) => lines().some((l) => l.vals[i] !== null)

  let plot!: HTMLDivElement
  const pointers = new Map<number, number>()
  const frac = (x: number) => { const b = plot.getBoundingClientRect(); return (x - b.left) / b.width }
  /** Ponto com dado mais perto do dedo. */
  const point = (x: number) => {
    const want = Math.floor(frac(x) * n())
    let best: number | null = null
    for (let i = 0; i < n(); i++) if (filled(i) && (best === null || Math.abs(i - want) < Math.abs(best - want))) best = i
    setHover(best)
  }
  const down = (e: PointerEvent) => { pointers.set(e.pointerId, e.clientX); plot.setPointerCapture(e.pointerId); point(e.clientX) }
  const up = (e: PointerEvent) => { pointers.delete(e.pointerId) }
  const move = (e: PointerEvent) => {
    const old = pointers.get(e.pointerId)
    if (old === undefined) return point(e.clientX)
    pointers.set(e.pointerId, e.clientX)
    const span = p.range.to - p.range.from
    if (pointers.size === 1) {
      if (e.clientX === old) return
      setHover(null)
      return p.setRange(pan(p.range, ((old - e.clientX) / plot.clientWidth) * span, Date.now() / 1000))
    }
    const other = [...pointers].find(([id]) => id !== e.pointerId)![1]
    const before = Math.abs(old - other), after = Math.abs(e.clientX - other)
    if (before > 10 && after > 10) p.setRange(zoom(p.range, before / after, p.range.from + frac((e.clientX + other) / 2) * span))
  }
  const wheel = (e: WheelEvent) => {
    if (!e.ctrlKey && !e.metaKey) return // sem Ctrl a página rola normalmente
    e.preventDefault()
    p.setRange(zoom(p.range, e.deltaY > 0 ? 1.25 : 0.8, p.range.from + frac(e.clientX) * (p.range.to - p.range.from)))
  }
  const key = (e: KeyboardEvent) => {
    const step = e.key === 'ArrowLeft' ? -1 : e.key === 'ArrowRight' ? 1 : 0
    if (!step) return
    e.preventDefault()
    e.stopPropagation() // as setas também são o direcional do projetor
    let i = (hover() ?? (step > 0 ? -1 : n())) + step
    while (i >= 0 && i < n() && !filled(i)) i += step
    if (i >= 0 && i < n()) setHover(i)
  }

  return (
    <section class="card" data-testid={p.testid}>
      <CardHead title={p.title} info={p.info} />
      <Show when={lines().length > 1}>
        <div class="tc-legend"><For each={lines()}>{(l) => <span><i style={{ background: l.color }} />{l.label}</span>}</For></div>
      </Show>
      <div class="tc">
        <div class="tc-y"><For each={sc().ticks}>{(v) => <span style={{ top: `${yPct(v)}%` }}>{v.toLocaleString('pt-BR')}</span>}</For></div>
        <div class="tc-plot" ref={plot} tabindex={0} role="img" aria-label={`${p.title}. Use as setas para ler os valores.`}
          onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} onPointerLeave={() => { if (!pointers.size) setHover(null) }}
          onWheel={wheel} onKeyDown={key} onBlur={() => setHover(null)}>
          <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" aria-hidden="true">
            <For each={sc().ticks}>{(v) => <line class="tc-grid" x1="0" x2={W} y1={(yPct(v) * H) / 100} y2={(yPct(v) * H) / 100} />}</For>
            <Show when={p.limit}>{(l) => <line class="tc-limit" x1="0" x2={W} y1={(yPct(l().value) * H) / 100} y2={(yPct(l().value) * H) / 100} />}</Show>
            <For each={lines()}>{(l) => <path class="tc-line" d={linePath(l.vals, W, H, sc().min, sc().max)} stroke={l.color} />}</For>
          </svg>
          <Show when={p.limit}>{(l) => <span class="tc-limit-tag" style={{ top: `${yPct(l().value)}%` }}>{l().label} {fmt(l().value)}</span>}</Show>
          <Show when={hover() !== null}>
            <i class="tc-cross" style={{ left: `${((hover()! + 0.5) / n()) * 100}%` }} />
            <div class="tc-tip" data-testid="chart-tip" role="status" style={hover()! < n() / 2 ? { left: `calc(${((hover()! + 0.5) / n()) * 100}% + 8px)` } : { right: `calc(${100 - ((hover()! + 0.5) / n()) * 100}% + 8px)` }}>
              <span class="muted">{dayLabel(timeAt(hover()!))} {timeLabel(timeAt(hover()!))}</span>
              <For each={lines()}>{(l) => <span><i style={{ background: l.color }} /><b>{fmt(l.vals[hover()!] ?? null)}</b> {l.label}</span>}</For>
            </div>
          </Show>
        </div>
        <div class="tc-x"><For each={timeTicks(p.range)}>{(t) => <span style={{ left: `${xPct(t.t)}%` }}>{t.label}</span>}</For></div>
      </div>
    </section>
  )
}
