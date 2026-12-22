import { For, createMemo, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { duration } from '../lib/format'

const days = ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb']
const hours = Array.from({ length: 24 }, (_, h) => h)
// do fundo escuro ao claro: quanto mais claro, mais tempo de luz
const ramp = ['#0f4a96', '#1b64be', '#2370cd', '#519ced', '#84b9f3', '#cce3fd']

/** Luz acesa por dia da semana e hora, somada no período. */
export function LightHeatmap(p: { heat: number[][] }) {
  const [at, setAt] = createSignal<[number, number] | null>(null)
  const top = createMemo(() => {
    let best: [number, number] = [0, 0]
    p.heat.forEach((row, d) => row.forEach((v, h) => { if (v > p.heat[best[0]][best[1]]) best = [d, h] }))
    return best
  })
  const say = ([d, h]: [number, number]) => `${days[d]}, ${h}h: ${duration(p.heat[d][h])}`
  const total = () => p.heat.flat().reduce((a, b) => a + b, 0)
  const color = (v: number) => (v <= 0 ? 'var(--surface-2)' : ramp[Math.min(5, Math.floor((v / p.heat[top()[0]][top()[1]]) * 5.999))])
  return (
    <section class="card" data-testid="light-heat">
      <CardHead title="Luz acesa" info="Tempo de luz acesa somado por dia da semana e hora. Toque num quadrado para ver o valor." />
      <p class="hint" style={{ margin: 0 }} role="status">{at() ? say(at()!) : `Total ${duration(total())}. Pico em ${say(top())}`}</p>
      <div class="lh" role="img" aria-label={`Total ${duration(total())}. Pico em ${say(top())}`} onPointerLeave={() => setAt(null)}>
        <For each={days.map((_, d) => d)}>
          {(d) => (
            <>
              <span>{days[d]}</span>
              <For each={hours}>{(h) => <i style={{ background: color(p.heat[d][h]) }} onPointerEnter={() => setAt([d, h])} onPointerDown={() => setAt([d, h])} />}</For>
            </>
          )}
        </For>
        <span />
        <For each={[0, 6, 12, 18]}>{(h) => <span class="lh-h">{h}h</span>}</For>
      </div>
    </section>
  )
}
