import { For } from 'solid-js'

export type SegItem<T> = [id: T, label: string, tip?: string]

/** Escolha entre poucas opções lado a lado, em uma linha. Para trocar de seção da tela, use Tabs. */
export function Seg<T extends string | number | boolean>(p: { label: string; items: readonly SegItem<T>[]; value: T | null; onPick: (t: T) => void; testid?: string; class?: string }) {
  return (
    <div class={p.class ? `seg ${p.class}` : 'seg'} role="group" aria-label={p.label}>
      <For each={p.items}>{(it) => (
        <button type="button" aria-pressed={p.value === it[0] ? 'true' : 'false'} data-tip={it[2]}
          data-testid={p.testid && `${p.testid}-${it[0]}`} onClick={() => p.onPick(it[0])}>{it[1]}</button>
      )}</For>
    </div>
  )
}
