import { createSignal } from 'solid-js'
import type { JSX } from '@solidjs/web'

export function Spinner() {
  return <span class="spinner" aria-hidden="true" />
}

/**
 * Botao de acao assincrona (regra do painel): fica desabilitado e com spinner ate terminar.
 * `tip`: tooltip, so quando diz algo que o texto do botao nao diz (regra #33).
 */
export function AsyncButton(p: {
  run: () => Promise<unknown> | unknown
  tip?: string
  class?: string
  disabled?: boolean
  testid?: string
  children: JSX.Element
}) {
  const [busy, setBusy] = createSignal(false)
  const click = async () => {
    if (busy()) return
    setBusy(true)
    try { await p.run() } finally { setBusy(false) }
  }
  return (
    <button class={`${p.class ?? ''} with-icon`.trim()} data-tip={p.tip || undefined} aria-busy={busy() ? 'true' : undefined}
      disabled={busy() || p.disabled} onClick={click} data-testid={p.testid}>
      {busy() ? <Spinner /> : null}{p.children}
    </button>
  )
}
