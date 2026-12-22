import { beamApp } from './auth'

/** Ref de login lida no QR do projetor: link com #pair=<segredo> ou so o codigo de 6 digitos. */
export function pairRefFrom(text: string): { secret?: string; code?: string } | null {
  const t = text.trim()
  const m = t.match(/#pair=([\w-]+)/)
  if (m) return { secret: m[1] }
  const c = t.match(/^(\d{6})$/) ?? t.match(/[?&#]code=(\d{6})(?:\D|$)/)
  if (c) return { code: c[1] }
  return null
}

type Detector = { detect: (src: CanvasImageSource) => Promise<{ rawValue: string }[]> }
type DetectorCtor = new (o: { formats: string[] }) => Detector

const detectorCtor = (): DetectorCtor | undefined => (globalThis as { BarcodeDetector?: DetectorCtor }).BarcodeDetector

/** Da para ler QR aqui? App Android (ponte BeamApp) ou navegador com BarcodeDetector + camera. */
export function canScanQr(): boolean {
  if (beamApp()?.scanQr) return true
  return !!detectorCtor() && typeof navigator !== 'undefined' && !!navigator.mediaDevices?.getUserMedia
}

/** Leitor do app Android: abre a QrActivity e devolve o texto em window.onBeamQr. */
export function scanWithApp(onText: (t: string) => void): boolean {
  const b = beamApp()
  if (!b?.scanQr) return false
  ;(globalThis as unknown as { onBeamQr?: (t: string) => void }).onBeamQr = onText
  b.scanQr()
  return true
}

/** Le QR da camera traseira num <video>; resolve com o texto ou null se cancelado (signal). */
export async function scanWithCamera(video: HTMLVideoElement, signal: AbortSignal): Promise<string | null> {
  const Ctor = detectorCtor()
  if (!Ctor) throw new Error('Este navegador não lê QR. Digite o código.')
  const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false })
  try {
    video.srcObject = stream
    await video.play()
    const det = new Ctor({ formats: ['qr_code'] })
    while (!signal.aborted) {
      const r = await det.detect(video).catch(() => [])
      if (r.length && r[0].rawValue) return r[0].rawValue
      await new Promise((ok) => setTimeout(ok, 250))
    }
    return null
  } finally {
    stream.getTracks().forEach((t) => t.stop())
    video.srcObject = null
  }
}
