import { Show } from 'solid-js'
import { AsyncButton } from './AsyncButton'
import { Icon } from './Icon'
import { notify } from '../lib/store'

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

/** Abre a folha de compartilhamento do sistema (WhatsApp etc.); sem suporte, copia. */
async function share(d: { url: string; title: string; text: string }) {
  if (!navigator.share) return copy(d.url)
  try { await navigator.share(d) } catch (e) {
    if ((e as Error).name === 'AbortError') return // usuario fechou a folha
    await copy(d.url)
  }
}

/** Botoes Copiar e Compartilhar de um link (ex.: convite de sala). `compact` = so icones. */
export function ShareButtons(p: { url: string; title: string; text: string; compact?: boolean }) {
  return (
    <div class={`share-btns${p.compact ? ' compact' : ''}`}>
      <AsyncButton tip={p.compact ? 'Copiar link' : ''} testid="share-copy" run={() => copy(p.url)}>
        <Icon name="copy" /><Show when={!p.compact}>Copiar</Show>
      </AsyncButton>
      <AsyncButton tip={p.compact ? 'Compartilhar' : ''} testid="share-send" run={() => share({ url: p.url, title: p.title, text: p.text })}>
        <Icon name="share" /><Show when={!p.compact}>Compartilhar</Show>
      </AsyncButton>
    </div>
  )
}
