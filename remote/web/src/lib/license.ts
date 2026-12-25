import { createSignal } from 'solid-js'
import { req } from './api'
import { notify } from './store'

/** Licença de apoiador (#16): compra única no Google Play, pelo app do celular; vale para o projetor todo. */
export type License = { enabled: boolean; supporter: boolean; days: number; snoozed: boolean }
export type Purchase = { data: string; signature: string }
/** O que o app conta: preço, compra achada ou feita, e como terminou uma tentativa de compra. */
export type PlayNews = { price?: string; purchase?: Purchase & { confirmed: boolean }; pending?: boolean; canceled?: boolean; error?: string }
/** Ponte da versão da loja do app Android. A versão do GitHub não tem. */
type PlayBridge = { check(): void; buy(): void; done(data: string): void }

export const playUrl = 'https://play.google.com/store/apps/details?id=io.exorcist.beam'
export const playBridge = () => (globalThis as { BeamPlay?: PlayBridge }).BeamPlay

export const [license, setLicense] = createSignal<License | null>(null)
export const [price, setPrice] = createSignal('')
export const [buying, setBuying] = createSignal(false)
export const [asking, setAsking] = createSignal(false)

const SHOWN = 'hy300.licenseAsk'

/** O aviso aparece no máximo uma vez por dia, a partir do segundo dia de uso, e nunca para quem apoiou. */
export const shouldAsk = (l: License | null, lastShown: string | null, today: string) =>
  !!l?.enabled && !l.supporter && !l.snoozed && l.days >= 1 && lastShown !== today

/** Notícia do app. Só confirma a compra no Google depois que o projetor a guardou: sem isso, o Google devolve o dinheiro. */
export async function onPlay(n: PlayNews) {
  const mine = buying()
  if (n.price) setPrice(n.price)
  if (n.purchase) {
    const { confirmed, ...p } = n.purchase
    if (license()?.supporter && confirmed) return
    try {
      setLicense(await req<License>('POST', '/api/license', p))
      playBridge()?.done(p.data)
      setAsking(false)
      if (mine) notify('Obrigado por apoiar! 👻')
    } catch (e) {
      if (mine) notify(`${(e as Error).message.trim()}. Abra o painel de novo para tentar outra vez`)
    }
    setBuying(false)
    return
  }
  if (!mine || !(n.pending || n.canceled || n.error)) return
  setBuying(false)
  if (n.pending) notify('Pagamento em análise: a licença entra quando o Google confirmar')
  else if (n.error) notify(n.error)
}

export function buy() {
  setBuying(true)
  playBridge()!.buy()
}

export async function startLicense(guest: boolean) {
  let l: License
  try { l = await req<License>('GET', '/api/license') } catch { return }
  setLicense(l)
  if (!l.enabled || guest) return
  const today = new Date().toDateString()
  if (shouldAsk(l, localStorage.getItem(SHOWN), today)) {
    localStorage.setItem(SHOWN, today)
    setAsking(true)
  }
  if (!playBridge()) return
  ;(globalThis as { onBeamPlay?: (n: PlayNews) => void }).onBeamPlay = (n) => { onPlay(n) }
  playBridge()!.check()
}

export async function snooze() {
  try { setLicense(await req<License>('POST', '/api/admin/license/snooze')); setAsking(false) } catch (e) { notify((e as Error).message.trim()) }
}
