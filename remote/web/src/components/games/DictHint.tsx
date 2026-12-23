import { Show, createEffect, createSignal, onCleanup } from 'solid-js'
import { isWord } from '../../lib/letra'

/**
 * Ajuda para decidir se a palavra vale (#90): só informa, nunca tira ponto. Dicionário não tem nome
 * próprio nem toda flexão, então cada jogo escolhe qual resposta interessa. Sem rede não aparece nada.
 */
export function DictHint(p: { word: string; show: 'found' | 'missing' }) {
  const [found, setFound] = createSignal<boolean | null>(null)
  let seq = 0
  onCleanup(() => { seq = -1 })
  createEffect(() => p.word, (w) => {
    const n = ++seq
    setFound(null)
    if (/\s/.test(w.trim())) return
    isWord(w, { online: true }).then((ok) => { if (n === seq) setFound(ok) }).catch(() => {})
  })
  return (
    <Show when={found() === (p.show === 'found')}>
      <span class="hint" data-testid="dict-hint">{p.show === 'found' ? '📖 está no dicionário' : '📖 não achei no dicionário'}</span>
    </Show>
  )
}
