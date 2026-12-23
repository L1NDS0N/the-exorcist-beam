import { For } from 'solid-js'

/** Esqueleto de lista ou texto dentro de um card: `n` linhas, a última mais curta. */
export function Skeleton(p: { n?: number; testid?: string }) {
  const lines = () => Array.from({ length: p.n ?? 1 }, (_, i) => i)
  return (
    <div class="opts skeleton" aria-busy="true" aria-label="Carregando" data-testid={p.testid}>
      <For each={lines()}>{(i) => <span class={i > 0 && i === lines().length - 1 ? 'sk sk-line short' : 'sk sk-line'} />}</For>
    </div>
  )
}
