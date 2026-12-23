import { Show, createSignal, onCleanup } from 'solid-js'
import type { MediaItem, MediaKind } from '../lib/favorites'
import { OWN_SECONDS, prepareImage, prepareSound, type Prepared } from '../lib/ownmedia'
import { previewing, stopPreview, togglePreview } from '../lib/reactions'
import { AsyncButton, Spinner } from './AsyncButton'
import { Icon } from './Icon'

/** Imagem, GIF ou áudio do próprio aparelho (#113): escolhe, vê ou ouve antes e manda. */
export function OwnMedia(p: { pick: (it: MediaItem) => unknown; action: string }) {
  const [got, setGot] = createSignal<(Prepared & { url: string; label: string }) | null>(null)
  const [busy, setBusy] = createSignal(false)
  const [err, setErr] = createSignal('')
  // o endereço da prévia morre com esta tela, a não ser que quem recebeu ainda precise dele
  let url = ''
  let alive = true
  const drop = () => { stopPreview(); if (url) URL.revokeObjectURL(url); url = '' }
  onCleanup(() => { alive = false; drop() })
  const choose = async (kind: MediaKind, input: HTMLInputElement) => {
    const f = input.files?.[0]
    input.value = '' // escolher o mesmo arquivo de novo também conta
    if (!f) return
    setErr(''); setGot(null); setBusy(true); drop()
    try {
      const r = await (kind === 'img' ? prepareImage(f) : prepareSound(f))
      if (!alive) return
      url = URL.createObjectURL(r.file)
      setGot({ ...r, url, label: kind === 'img' ? 'Imagem' : 'Áudio' })
    } catch (e) { setErr((e as Error).message) } finally { setBusy(false) }
  }
  const use = async () => {
    const g = got()!
    stopPreview()
    await p.pick({ kind: g.kind, url: g.url, label: g.label, file: g.file })
  }
  return (
    <div class="own-media" data-testid="own-media">
      <div class="row">
        <label class={busy() ? 'drop compact busy' : 'drop compact'}><Icon name="camera" /><span>Imagem ou GIF</span>
          <input type="file" accept="image/*" disabled={busy()} data-testid="own-img" onChange={(e) => choose('img', e.currentTarget)} /></label>
        <label class={busy() ? 'drop compact busy' : 'drop compact'}><Icon name="volUp" /><span>Áudio</span>
          <input type="file" accept="audio/*" disabled={busy()} data-testid="own-sound" onChange={(e) => choose('sound', e.currentTarget)} /></label>
      </div>
      <Show when={busy()}><p class="hint with-icon" role="status"><Spinner /> Preparando…</p></Show>
      <Show when={err()}><p class="error" role="alert">{err()}</p></Show>
      <Show when={got()} keyed>{(g) => (
        <div class="own-preview" data-testid="own-preview">
          <Show when={g.kind === 'img'} fallback={
            <button type="button" class="with-icon" onClick={() => togglePreview(g.url)}>
              <Icon name={previewing() === g.url ? 'stop' : 'play'} /> {previewing() === g.url ? 'Parar' : 'Ouvir antes'}
            </button>}>
            <img src={g.url} alt="Prévia da imagem escolhida" />
          </Show>
          <Show when={g.note}><p class="hint">{g.note}</p></Show>
          <AsyncButton class="primary" run={use} testid="own-send">{p.action}</AsyncButton>
        </div>
      )}</Show>
      <p class="hint">O projetor não grava nada: a mídia some depois de 1 minuto. Áudio de até {OWN_SECONDS} s.</p>
    </div>
  )
}
