import { Show } from 'solid-js'
import { AsyncButton } from './AsyncButton'
import { Icon } from './Icon'
import { notify } from '../lib/store'
import { canShareSheet, shareSheet, type ShareData } from '../lib/sharesheet'

/** Copia texto: Clipboard API (HTTPS/localhost) com fallback por execCommand. */
export async function copyText(text: string) {
  try {
    if (navigator.clipboard?.writeText) { await navigator.clipboard.writeText(text); return }
  } catch { /* cai no fallback */ }
  const ta = document.createElement('textarea')
  ta.value = text
  ta.setAttribute('readonly', '')
  ta.style.cssText = 'position:fixed;opacity:0;top:0;left:0'
  document.body.appendChild(ta)
  ta.select()
  const ok = document.execCommand('copy')
  ta.remove()
  if (!ok) throw new Error('copy')
}

async function copy(url: string) {
  try { await copyText(url); notify('Copiado') } catch { notify('Não deu para copiar') }
}

/** Abre a folha de compartilhamento do sistema (WhatsApp etc.) com o QR e o texto. */
async function share(d: ShareData) {
  try { if (!(await shareSheet(d))) await copy(d.url) } catch (e) {
    if ((e as Error).name === 'AbortError') return // usuario fechou a folha
    notify('Não deu para compartilhar')
  }
}

/** Botoes Copiar e Compartilhar de um link (ex.: convite de sala). `compact` = so icones; `qr` = linhas do QR (vai como imagem). */
export function ShareButtons(p: { url: string; title: string; text: string; qr?: string[]; compact?: boolean }) {
  return (
    <div class={`share-btns${p.compact ? ' compact' : ''}`}>
      <AsyncButton tip={p.compact ? 'Copiar link' : ''} testid="share-copy" run={() => copy(p.url)}>
        <Icon name="copy" /><Show when={!p.compact}>Copiar</Show>
      </AsyncButton>
      <Show when={canShareSheet()}>
        <AsyncButton tip={p.compact ? 'Compartilhar' : ''} testid="share-send" run={() => share({ url: p.url, title: p.title, text: p.text, qr: p.qr })}>
          <Icon name="share" /><Show when={!p.compact}>Compartilhar</Show>
        </AsyncButton>
      </Show>
    </div>
  )
}
