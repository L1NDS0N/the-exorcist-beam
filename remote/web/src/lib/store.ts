import { createSignal } from 'solid-js'
import { api, type State } from './api'
import type { RGB } from './palette'
import { push, type Sample } from './series'
import { normalize, type ShortcutId } from './shortcuts'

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

// Padrao: 1 print por minuto
export const [previewEvery, setPreviewEvery] = persisted('hy300.previewEvery', 60)
/** No PC, a coluna do controle ao lado das telas. */
export const [asideOn, setAsideOn] = persisted('hy300.aside', true)
export const [ambientOn, setAmbientOn] = persisted('hy300.ambient', true)

const [rawShortcuts, saveShortcuts] = persisted<ShortcutId[] | null>('hy300.shortcuts', null)
/** Atalhos secundarios do controle, na ordem escolhida (padrao enquanto nao configurado). */
export const shortcuts = () => normalize(rawShortcuts())
export const setShortcuts = (v: ShortcutId[]) => saveShortcuts(v)

export const [state, setState] = createSignal<State | null>(null)
export const [online, setOnline] = createSignal(true)
/** URL do ultimo print (compartilhado entre Inicio e Espelho). */
export const [shotUrl, setShotUrl] = createSignal<string | null>(null)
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

/** Estatisticas abertas (vale para todas as telas; fechadas = nada e medido). */
export const [statsOpen, setStatsOpen] = persisted('hy300.statsOpen', false)

type Parts = { stats?: boolean; np?: boolean }

/** Busca o estado, pedindo ao projetor so as partes desejadas, e mescla. */
export const [samples, setSamples] = createSignal<Sample[]>([])

export async function refreshState(p: Parts = {}) {
  const qs = [p.stats && 'stats=1', p.np && 'np=1'].filter(Boolean).join('&')
  try {
    const s = await api.state(qs)
    setClockSkew(new Date(s.serverTime).getTime() - Date.now())
    setOnline(true)
    if (p.stats && s.mem) {
      const z = s.thermal ?? []
      const ram = s.mem.totalMB ? Math.round((1 - s.mem.availableMB / s.mem.totalMB) * 100) : 0
      setSamples((l) => push(l, { t: Date.now(), temp: z.length ? Math.max(...z.map((x) => x.celsius)) : null, cpu: Math.round(s.cpu ?? 0), ram }))
    }
    setState((old) => {
      const m: State = { ...(old ?? s), schedule: s.schedule, serverTime: s.serverTime }
      if (p.stats) Object.assign(m, { thermal: s.thermal, mem: s.mem, cpu: s.cpu, cores: s.cores, uptimeSec: s.uptimeSec })
      if (p.np) m.nowPlaying = s.nowPlaying
      return m
    })
  } catch {
    setOnline(false)
  }
}

/**
 * So o basico ao abrir (programacao, luz). Estatisticas: a cada 3 s, apenas com o
 * painel de estatisticas aberto e a aba visivel. Devolve a funcao de parada.
 */
export function startPolling(): () => void {
  let timer: number | undefined
  const loop = async () => {
    if (statsOpen() && document.visibilityState === 'visible') await refreshState({ stats: true })
    timer = window.setTimeout(loop, 3000)
  }
  refreshState({ stats: statsOpen() })
  timer = window.setTimeout(loop, 3000)
  const clock = window.setInterval(() => setNow(Date.now()), 1000)
  const onVis = () => { if (document.visibilityState === 'visible') refreshState({ stats: statsOpen() }) }
  document.addEventListener('visibilitychange', onVis)
  return () => {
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
  try { await api.key(key) } catch (e) {
    const m = (e as Error).message
    notify(m.startsWith('Modo só-leitura') ? m.trim() : 'Não deu para falar com o projetor')
  }
}
