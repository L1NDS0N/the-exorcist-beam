import { onCleanup, onSettled } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { openDialog } from '../lib/dialog'
import { Icon } from './Icon'

/** Gaveta no celular, painel central no PC. */
export function Sheet(p: { title: string; onClose: () => void; children: JSX.Element }) {
  let box!: HTMLDivElement
  let release = () => {}
  onSettled(() => { release = openDialog(box, () => p.onClose()) })
  onCleanup(() => release())
  return (
    <>
      <div class="scrim" onClick={() => p.onClose()} />
      <div class="sheet" ref={box} tabindex={-1} role="dialog" aria-modal="true" aria-label={p.title}>
        <div class="grab mobile-only" />
        <header>
          <h2>{p.title}</h2>
          <button data-tip="Fechar" aria-label="Fechar" onClick={() => p.onClose()}><Icon name="close" /></button>
        </header>
        {p.children}
      </div>
    </>
  )
}
