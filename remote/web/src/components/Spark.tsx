import { For } from 'solid-js'
import { points } from '../lib/series'

/** Grafico de linha minimo em SVG (sem biblioteca). */
export function Spark(p: { lines: { vals: (number | null)[]; cls: string }[]; min: number; max: number; label: string }) {
  return (
    <svg class="spark" viewBox="0 0 100 30" preserveAspectRatio="none" role="img" aria-label={p.label}>
      <For each={p.lines}>{(l) => <polyline class={l.cls} points={points(l.vals, 100, 30, p.min, p.max)} />}</For>
    </svg>
  )
}
