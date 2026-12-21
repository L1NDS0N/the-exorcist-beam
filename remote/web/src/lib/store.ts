import { createSignal } from 'solid-js'
import { api, type State } from './api'
import type { RGB } from './palette'

/** Persiste um valor simples no localStorage. */
function persisted<T>(key: string, initial: T) {
  let start = initial
  try {
    const raw = localStorage.getItem(key)
    if (raw !== null) start = JSON.parse(raw) as T
  } catch { /* valor invalido: usa o padrao */ }
  const [get, set] = createSignal<T>(start as Exclude<T, Function>)
  return [get, (v: T) => { localStorage.setItem(key, JSON.stringify(v)); set(() => v) }] as const
}

export const [previewEvery, setPreviewEvery] = persisted('hy300.previewEvery', 60)
export const [ambientOn, setAmbientOn] = persisted('hy300.ambient', true)

export const [state, setState] = createSignal<State | null>(null)
export const [online, setOnline] = createSignal(true)
export const [palette, setPalette] = createSignal<RGB[] | null>(null)
/** Diferenca entre o relogio do projetor e o do navegador (ms). */
export const [clockSkew, setClockSkew] = createSignal(0)
export const [now, setNow] = createSignal(Date.now())
export const [toast, setToast] = createSignal<string | null>(null)

let toastTimer: number | undefined
export function notify(msg: string) {
  setToast(msg)
  clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => setToast(null), 2600)
}

/** Atualiza o estado a cada 3 s enquanto a aba esta visivel. Devolve a funcao de parada. */
export function startPolling(): () => void {
  let stopped = false
  let timer: number | undefined
  const tick = async () => {
    if (stopped) return
    if (document.visibilityState === 'visible') {
      try {
        const s = await api.state()
        setState(() => s)
        setClockSkew(new Date(s.serverTime).getTime() - Date.now())
        setOnline(true)
      } catch {
        setOnline(false)
      }
    }
    timer = window.setTimeout(tick, 3000)
  }
  tick()
  const clock = window.setInterval(() => setNow(Date.now()), 1000)
  const onVis = () => { if (document.visibilityState === 'visible') { clearTimeout(timer); tick() } }
  document.addEventListener('visibilitychange', onVis)
  return () => {
    stopped = true
    clearTimeout(timer)
    clearInterval(clock)
    document.removeEventListener('visibilitychange', onVis)
  }
}

/** Segundos restantes do agendamento ativo, no relogio do projetor. */
export function scheduleRemaining(): number | null {
  const j = state()?.schedule
  if (!j) return null
  return (new Date(j.at).getTime() - (now() + clockSkew())) / 1000
}

/** Envia uma tecla com vibracao curta no celular. */
export async function press(key: Parameters<typeof api.key>[0]) {
  navigator.vibrate?.(8)
  try { await api.key(key) } catch { notify('Não deu para falar com o projetor') }
}
