import { For, Show, createSignal } from 'solid-js'
import type { PlayerStatus } from '../lib/api'
import { IconBtn } from './IconBtn'

const fmt = (ms: number) => {
  const s = Math.max(0, Math.floor(ms / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}
const speeds = [0.5, 1, 1.25, 1.5, 2]
const maxBoost = 1200 // milibels: +12 dB
const boostText = (mb: number) => (mb > 0 ? `+${Math.round(mb / 100)} dB` : 'Normal')

/** Barra que segue o dedo: a leitura periodica do projetor so volta a valer depois de soltar. */
function useDrag(real: () => number, pick: (v: number) => void) {
  const [drag, setDrag] = createSignal<number | null>(null)
  const drop = () => { setTimeout(() => setDrag(null), 100) } // depois do change, que vem apos o pointerup
  return {
    value: () => drag() ?? real(),
    drop,
    input: (e: { currentTarget: HTMLInputElement }) => { setDrag(+e.currentTarget.value) },
    change: (e: { currentTarget: HTMLInputElement }) => { pick(+e.currentTarget.value); setDrag(null) },
  }
}

/** Player do projetor: progresso, botoes (com a velocidade ao lado), volume extra em rampa e equalizador. */
export function CastPlayer(p: {
  s: PlayerStatus
  /** posição na fila, já em texto ('' = só este) */
  place?: string
  /** comando ao player; `patch` e o estado esperado, mostrado antes da resposta */
  ctl: (cmd: string, v?: string, patch?: Partial<PlayerStatus>) => void
  step: (n: number) => void
}) {
  const seek = useDrag(() => p.s.position, (v) => p.ctl('seek', String(v), { position: v }))
  const boost = useDrag(() => p.s.boost, (v) => p.ctl('boost', String(v), { boost: v }))
  const rel = (ms: number) => p.ctl('rel', String(ms), { position: Math.min(p.s.duration || Infinity, Math.max(0, p.s.position + ms)) })
  return (
    <section class="card" data-testid="cast-player">
      <div class="card-head">
        <h2 class="player-title">{p.s.title}</h2>
        <Show when={p.place}><span class="hint nowrap">{p.place}</span></Show>
        <IconBtn icon="close" tip="Fechar o player no projetor" onClick={() => p.ctl('stop')} />
      </div>
      <Show when={p.s.kind !== 'image'}>
        <div class="player">
          <input type="range" class="seek" min="0" max={p.s.duration || 1} step="1000" value={seek.value()} aria-label="Posição" aria-valuetext={fmt(seek.value())}
              onInput={seek.input} onChange={seek.change} onPointerUp={seek.drop} onPointerCancel={seek.drop} onBlur={seek.drop} />
          <div class="time"><span>{fmt(seek.value())}</span><span>{fmt(p.s.duration)}</span></div>
          <div class="cast-btns">
            <IconBtn icon="prev" tip="Anterior da fila" onClick={() => p.step(-1)} />
            <IconBtn icon="back10" tip="Voltar 10 segundos" onClick={() => rel(-10000)} />
            <IconBtn icon={p.s.playing ? 'pause' : 'play'} tip={p.s.playing ? 'Pausar' : 'Tocar'} primary onClick={() => p.ctl('toggle', '', { playing: !p.s.playing })} />
            <IconBtn icon="fwd10" tip="Avançar 10 segundos" onClick={() => rel(10000)} />
            <IconBtn icon="next" tip="Próximo da fila" onClick={() => p.step(1)} />
            <span class={p.s.speed === 1 ? 'speed' : 'speed on'} data-tip="Velocidade">
              <select aria-label="Velocidade" value={String(p.s.speed)} onChange={(e) => p.ctl('speed', e.currentTarget.value, { speed: +e.currentTarget.value })}>
                <For each={speeds}>{(v) => <option value={String(v)}>{v}×</option>}</For>
              </select>
            </span>
          </div>
          <div class="player-extras">
            <div class="ctl-row">
              <span>Volume extra</span>
              <span class="ramp" style={{ '--p': String(boost.value() / maxBoost) }}>
                <input type="range" min="0" max={maxBoost} step="100" value={boost.value()} aria-label="Volume extra" aria-valuetext={boostText(boost.value())}
              onInput={boost.input} onChange={boost.change} onPointerUp={boost.drop} onPointerCancel={boost.drop} onBlur={boost.drop} />
              </span>
              <output>{boostText(boost.value())}</output>
            </div>
            <Show when={p.s.presets?.length}>
              <label class="ctl-row">Equalizador
                <select value={String(p.s.eq)} onChange={(e) => p.ctl('eq', e.currentTarget.value, { eq: +e.currentTarget.value })}>
                  <option value="-1">Normal</option>
                  <For each={p.s.presets}>{(n, i) => <option value={String(i())}>{n}</option>}</For>
                </select>
              </label>
            </Show>
          </div>
        </div>
      </Show>
    </section>
  )
}
