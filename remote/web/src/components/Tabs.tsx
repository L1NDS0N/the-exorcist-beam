import { For, Show, createSignal } from 'solid-js'

export type TabItem<T extends string> = [id: T, label: string]

/** Aba atual, lembrada neste navegador. Se a guardada não existe mais para esta pessoa, vale a primeira. */
export function useTab<T extends string>(key: string, items: () => TabItem<T>[]) {
  const [saved, setSaved] = createSignal(localStorage.getItem(key))
  const tab = (): T => (items().find((i) => i[0] === saved()) ?? items()[0])[0]
  const go = (t: T) => { setSaved(() => t); localStorage.setItem(key, t) }
  return [tab, go] as const
}

/** Abas de um menu (regra #32). `sub`: segundo nível, dentro de uma aba. Rolam de lado quando não cabem. */
export function Tabs<T extends string>(p: { label: string; items: TabItem<T>[]; value: T; onPick: (t: T) => void; sub?: boolean }) {
  return (
    <Show when={p.items.length > 1}>
      <div class={p.sub ? 'tabs sub' : 'tabs'} role="group" aria-label={p.label}>
        <For each={p.items}>{(it) => (
          <button aria-pressed={String(p.value === it[0]) as 'true' | 'false'}
            onClick={(e) => { p.onPick(it[0]); e.currentTarget.scrollIntoView({ block: 'nearest', inline: 'nearest' }) }}>{it[1]}</button>
        )}</For>
      </div>
    </Show>
  )
}
