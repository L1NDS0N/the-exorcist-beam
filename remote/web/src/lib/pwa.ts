import { createSignal } from 'solid-js'

type BIP = Event & { prompt: () => Promise<void>; userChoice: Promise<{ outcome: string }> }

/** Evento de instalar (Chrome/Edge/Android). null = indisponivel ou ja instalado. */
export const [installEvt, setInstallEvt] = createSignal<BIP | null>(null)
export const [swReady, setSwReady] = createSignal(false)

/** Registra o service worker (precisa de contexto seguro; com certificado autoassinado o navegador recusa). */
export function registerSW() {
  // painel atualizado com esta aba aberta: o pedaço antigo não existe mais no projetor; recarrega uma vez
  addEventListener('vite:preloadError', (e) => {
    try {
      if (Date.now() - Number(sessionStorage.getItem('hy300.reload') ?? 0) < 60_000) return
      sessionStorage.setItem('hy300.reload', String(Date.now()))
    } catch { return }
    e.preventDefault()
    location.reload()
  })
  addEventListener('beforeinstallprompt', (e) => { e.preventDefault(); setInstallEvt(() => e as BIP) })
  addEventListener('appinstalled', () => setInstallEvt(null))
  if (!('serviceWorker' in navigator) || !isSecureContext) return
  navigator.serviceWorker.register('/sw.js').then(() => navigator.serviceWorker.ready).then(() => setSwReady(true)).catch(() => setSwReady(false))
}

const b64 = (s: string) => {
  const p = (s + '='.repeat((4 - (s.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/')
  return Uint8Array.from(atob(p), (c) => c.charCodeAt(0))
}

export async function pushState(): Promise<'unsupported' | 'denied' | 'on' | 'off'> {
  if (!swReady() || !('PushManager' in window)) return 'unsupported'
  if (Notification.permission === 'denied') return 'denied'
  const reg = await navigator.serviceWorker.ready
  return (await reg.pushManager.getSubscription()) ? 'on' : 'off'
}

export async function enablePush() {
  if (await Notification.requestPermission() !== 'granted') throw new Error('Permissão de notificação negada')
  const { key } = await (await fetch('/api/push/key')).json()
  const reg = await navigator.serviceWorker.ready
  const sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: b64(key) })
  const r = await fetch('/api/push/subscribe', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(sub) })
  if (!r.ok) throw new Error(await r.text())
}

export async function disablePush() {
  const reg = await navigator.serviceWorker.ready
  const sub = await reg.pushManager.getSubscription()
  if (!sub) return
  await fetch('/api/push/unsubscribe', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ endpoint: sub.endpoint }) })
  await sub.unsubscribe()
}
