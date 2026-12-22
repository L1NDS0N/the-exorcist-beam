import { Show, createSignal, onCleanup } from 'solid-js'
import { canScanQr, scanWithApp, scanWithCamera } from '../lib/qrscan'
import { Icon } from './Icon'

/**
 * "Ler QR com a câmera": no app Android usa o leitor embutido (window.BeamApp.scanQr); no navegador,
 * BarcodeDetector + getUserMedia. Sem nenhum dos dois, o botao some.
 */
export function QrScanButton(p: { onText: (t: string) => void; onError?: (m: string) => void; disabled?: boolean; label?: string }) {
  const [open, setOpen] = createSignal(false)
  let video!: HTMLVideoElement
  let ctrl: AbortController | undefined
  const stop = () => { ctrl?.abort(); ctrl = undefined; setOpen(false) }
  onCleanup(() => { ctrl?.abort(); delete (window as unknown as { onBeamQr?: unknown }).onBeamQr })

  const start = () => {
    if (scanWithApp(p.onText)) return
    setOpen(true)
    ctrl = new AbortController()
    const c = ctrl
    queueMicrotask(() => scanWithCamera(video, c.signal)
      .then((t) => { if (t) { stop(); p.onText(t) } })
      .catch((e) => { stop(); p.onError?.((e as Error).message || 'Não deu para abrir a câmera') }))
  }

  return (
    <Show when={canScanQr()}>
      <Show when={open()} fallback={
        <button class="with-icon" type="button" onClick={start} disabled={p.disabled} style={{ padding: '10px' }}>
          <Icon name="qrcode" /> {p.label ?? 'Ler QR com a câmera'}
        </button>}>
        <video ref={video} muted playsinline aria-label="Câmera lendo o QR" style={{ width: '100%', 'border-radius': '8px', background: '#000' }} />
        <button type="button" onClick={stop} style={{ padding: '10px' }}>Cancelar leitura</button>
      </Show>
    </Show>
  )
}
