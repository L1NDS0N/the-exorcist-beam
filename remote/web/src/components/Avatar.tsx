import { Show, createSignal } from 'solid-js'
import { hue } from '../lib/chat'

/** Foto do Google; sem foto (ou sem internet), a inicial do nome. */
export function Avatar(p: { name: string; picture?: string }) {
  const [broken, setBroken] = createSignal(false)
  return (
    <span class={`avatar ${hue(p.name)}`} title={p.name} aria-hidden="true">
      <Show when={p.picture && !broken()} fallback={[...p.name][0]?.toUpperCase()}>
        <img src={p.picture} alt="" referrerpolicy="no-referrer" onError={() => setBroken(true)} />
      </Show>
    </span>
  )
}
