/**
 * Folha de compartilhamento do sistema (WhatsApp etc.) com o QR em PNG + texto.
 * Navegador: navigator.share (com arquivo se canShare aceitar). App Exorcist Beam (WebView,
 * sem navigator.share): ponte nativa ExorcistBeam.share(texto, pngBase64) -> ACTION_SEND.
 * Sem nenhum dos dois o botao Compartilhar nem aparece (o Copiar fica).
 */
export type ShareData = { url: string; title: string; text: string; qr?: string[] }

type NativeShare = { share?(text: string, pngBase64: string): void }
const native = (): NativeShare | undefined => (globalThis as { ExorcistBeam?: NativeShare }).ExorcistBeam

export function canShareSheet(): boolean {
  return typeof native()?.share === 'function' || (typeof navigator !== 'undefined' && typeof navigator.share === 'function')
}

/** Desenha as linhas do QR ('1' = modulo preto) num canvas com margem branca e devolve o PNG. */
export function qrPng(rows: string[], scale = 8): Promise<Blob | null> {
  const n = rows.length, pad = 4, size = (n + pad * 2) * scale
  const c = document.createElement('canvas')
  c.width = c.height = size
  const g = c.getContext('2d')
  if (!g) return Promise.resolve(null)
  g.fillStyle = '#fff'
  g.fillRect(0, 0, size, size)
  g.fillStyle = '#000'
  rows.forEach((r, y) => [...r].forEach((ch, x) => { if (ch === '1') g.fillRect((x + pad) * scale, (y + pad) * scale, scale, scale) }))
  return new Promise((ok) => c.toBlob((b) => ok(b), 'image/png'))
}

const toBase64 = async (b: Blob) => {
  const bytes = new Uint8Array(await b.arrayBuffer())
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}

/** Abre a folha do sistema. Devolve false se nao ha como (quem chama decide o que fazer). */
export async function shareSheet(d: ShareData): Promise<boolean> {
  const message = `${d.text} ${d.url}`.trim()
  const png = d.qr?.length ? await qrPng(d.qr).catch(() => null) : null
  const n = native()
  if (typeof n?.share === 'function') {
    n.share(message, png ? await toBase64(png) : '')
    return true
  }
  if (typeof navigator === 'undefined' || typeof navigator.share !== 'function') return false
  if (png && typeof File !== 'undefined') {
    const file = new File([png], 'qr-sala.png', { type: 'image/png' })
    if (navigator.canShare?.({ files: [file] })) {
      // url some em alguns apps quando vai com arquivo: vai junto no texto
      await navigator.share({ title: d.title, text: message, files: [file] })
      return true
    }
  }
  await navigator.share({ title: d.title, text: d.text, url: d.url })
  return true
}
