import { Show, createSignal } from 'solid-js'
import { hue } from '../lib/chat'
import { stillOf } from '../lib/emoji'
import { LazyAnim } from './LazyAnim'

/**
 * Foto do usuário; sem foto (ou sem internet), a inicial do nome.
 * Foto animada conhecida (Noto, memegen) fica parada e anima só no hover/foco quando visível (#60).
 */
export function Avatar(p: { name: string; picture?: string; animate?: boolean }) {
  const [broken, setBroken] = createSignal(false)
  return (
    <span class={`avatar ${hue(p.name)}`} aria-hidden="true">
      <Show when={p.picture && !broken()} fallback={[...p.name][0]?.toUpperCase()}>
        <Show when={stillOf(p.picture)} fallback={<img src={p.picture} alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer" onError={() => setBroken(true)} />}>
          <LazyAnim still={stillOf(p.picture)!} anim={p.picture!} active={p.animate} onError={() => setBroken(true)} />
        </Show>
      </Show>
    </span>
  )
}
