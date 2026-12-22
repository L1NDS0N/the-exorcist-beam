import type { JSX } from '@solidjs/web'
import { Icon } from './Icon'

/** Gaveta no celular, painel central no PC. */
export function Sheet(p: { title: string; onClose: () => void; children: JSX.Element }) {
  return (
    <>
      <div class="scrim" onClick={() => p.onClose()} />
      <div class="sheet" role="dialog" aria-modal="true" aria-label={p.title}>
        <div class="grab mobile-only" />
        <header>
          <h2 style={{ 'font-size': '16px' }}>{p.title}</h2>
          <button data-tip="Fechar" aria-label="Fechar" onClick={() => p.onClose()}><Icon name="close" /></button>
        </header>
        {p.children}
      </div>
    </>
  )
}
