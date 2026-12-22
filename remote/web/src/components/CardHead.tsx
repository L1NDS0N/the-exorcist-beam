import { Show } from 'solid-js'
import { Icon } from './Icon'
import type { IconName } from '../lib/icons'

/** Título do card com o botão ⓘ no canto superior direito; a descrição longa aparece no tooltip (regra #23). */
export function CardHead(p: { title: string; icon?: IconName; info?: string }) {
  return (
    <div class="card-head">
      <h2><Show when={p.icon}><Icon name={p.icon!} /> </Show>{p.title}</h2>
      <Show when={p.info}>
        <span class="info" tabindex={0} role="note" aria-label={p.info} data-tip={p.info}>i</span>
      </Show>
    </div>
  )
}
