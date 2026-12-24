import { Show } from 'solid-js'
import type { JSX } from '@solidjs/web'
import type { IconName } from '../lib/icons'
import { Icon } from './Icon'

/** Lista vazia: ícone, frase e, se houver, o que fazer (`children`: botão). */
export function Empty(p: { icon: IconName; text: string; hint?: string; children?: JSX.Element }) {
  return (
    <div class="empty" data-testid="empty">
      <Icon name={p.icon} />
      <p>{p.text}</p>
      <Show when={p.hint}><p class="hint">{p.hint}</p></Show>
      {p.children}
    </div>
  )
}
