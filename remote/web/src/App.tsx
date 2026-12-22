import { For, Show, createSignal, onCleanup, onSettled } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { isTypingTarget, shortcutFor } from './lib/keymap'
import { countdown } from './lib/format'
import { api } from './lib/api'
import { notify, online, press, scheduleRemaining, setState, startPolling, state, toast } from './lib/store'
import { Ambient } from './components/Ambient'
import { Icon } from './components/Icon'
import { Logo } from './components/Logo'
import { Tiles } from './components/Tiles'
import { RemoteBlock, type Handlers } from './components/Remote'
import { ControlSheet, HelpSheet, ScheduleSheet, TextSheet } from './components/Sheets'
import { ChatSheet, OnlineButton } from './components/Chat'
import { startLive } from './lib/live'
import { Home } from './pages/Home'
import { Screen } from './pages/Screen'
import { Monitor } from './pages/Monitor'
import { Apps } from './pages/Apps'
import { Config } from './pages/Config'
import { Games } from './pages/Games'
import type { IconName } from './lib/icons'

type Page = 'home' | 'mirror' | 'monitor' | 'apps' | 'games' | 'config'
type SheetName = 'control' | 'pad' | 'text' | 'schedule' | 'help' | 'chat' | null
const pages: { id: Page; label: string; icon: IconName }[] = [
  { id: 'home', label: 'Início', icon: 'home' },
  { id: 'mirror', label: 'Espelho', icon: 'cast' },
  { id: 'monitor', label: 'Monitor', icon: 'activity' },
  { id: 'apps', label: 'Apps', icon: 'apps' },
  { id: 'games', label: 'Jogos', icon: 'dice' },
  { id: 'config', label: 'Config', icon: 'settings' },
]

export default function App() {
  const [page, setPage] = createSignal<Page>('home')
  const [sheet, setSheet] = createSignal<SheetName>(null)
  const on: Handlers = { keyboard: () => setSheet('text'), touchpad: () => setSheet('pad'), schedule: () => setSheet('schedule') }

  const onKey = (e: KeyboardEvent) => {
    if (sheet()) {
      if (e.key === 'Escape') setSheet(null)
      return
    }
    if (isTypingTarget(document.activeElement)) return
    const s = shortcutFor(e)
    if (!s) return
    e.preventDefault()
    if (s.kind === 'key') press(s.key)
    else if (s.action === 'type') setSheet('text')
    else if (s.action === 'help') setSheet('help')
    else notify('Comando de voz chega no marco 2')
  }
  onSettled(() => {
    window.addEventListener('keydown', onKey)
  })
  const stop = startPolling()
  const stopLive = startLive()
  onCleanup(() => { stop(); stopLive(); window.removeEventListener('keydown', onKey) })

  const cancelSchedule = async () => {
    await api.cancelSchedule().catch(() => {})
    setState((s) => (s ? { ...s, schedule: null } : s))
    notify('Programação cancelada')
  }

  const view = (): JSX.Element => {
    switch (page()) {
      case 'mirror': return <Screen />
      case 'monitor': return <Monitor />
      case 'apps': return <Apps />
      case 'games': return <Games />
      case 'config': return <Config />
      default: return <Home on={on} />
    }
  }

  return (
    <>
      <Ambient />
      <Show when={!online()}>
        <div class="offline" role="status">Sem conexão com o projetor. Tentando de novo…</div>
      </Show>
      <div class="app">
        <header class="top">
          <h1 class="brand-head"><Logo size={28} /> The Exorcist Beam</h1>
          <div style={{ display: 'flex', gap: '8px', 'align-items': 'center' }}>
            <Show when={scheduleRemaining() !== null}>
              <span class="pill lilac" data-testid="schedule-pill">
                <Icon name="clock" /> {countdown(scheduleRemaining() ?? 0)}
                <button data-tip="Cancelar programação" aria-label="Cancelar programação" onClick={cancelSchedule}><Icon name="close" /></button>
              </span>
            </Show>
            <Show when={state() && !state()!.awake}>
              <span class="pill off"><Icon name="bulbOff" /> luz apagada</span>
            </Show>
            <OnlineButton onClick={() => setSheet('chat')} />
          </div>
        </header>

        <nav class="side" aria-label="Seções">
          <For each={pages}>
            {(p) => (
              <button data-tip={`Abrir ${p.label}`} aria-current={page() === p.id ? 'page' : undefined} onClick={() => setPage(p.id)}>
                <Icon name={p.icon} /> {p.label}
              </button>
            )}
          </For>
          <button data-tip="Programar uma ação (apagar a luz, pausar, desligar)" onClick={() => setSheet('schedule')}><Icon name="clock" /> Programar</button>
        </nav>

        <main class="main">{view()}</main>

        <aside class="aside" aria-label="Controle">
          <Tiles />
          <RemoteBlock on={on} />
          <div class="shortcuts">
            <span><span class="kbd">←↑→↓</span> navegar</span><span><span class="kbd">Enter</span> OK</span>
            <span><span class="kbd">Esc</span> voltar</span><span><span class="kbd">T</span> digitar</span>
            <span><span class="kbd">?</span> todos os atalhos</span>
          </div>
        </aside>

        <nav class="nav" aria-label="Seções">
          <For each={pages}>
            {(p) => (
              <button data-tip={`Abrir ${p.label}`} aria-current={page() === p.id ? 'page' : undefined} onClick={() => setPage(p.id)}>
                <Icon name={p.icon} /><span>{p.label}</span>
              </button>
            )}
          </For>
        </nav>
      </div>

      <button data-tip="Abrir controle" class="fab" aria-label="Abrir controle" onClick={() => setSheet('control')}><Icon name="gamepad" /></button>

      <Show when={sheet() === 'control' || sheet() === 'pad'}>
        <ControlSheet onClose={() => setSheet(null)} on={on} pad={sheet() === 'pad'} />
      </Show>
      <Show when={sheet() === 'text'}><TextSheet onClose={() => setSheet(null)} /></Show>
      <Show when={sheet() === 'schedule'}><ScheduleSheet onClose={() => setSheet(null)} /></Show>
      <Show when={sheet() === 'chat'}><ChatSheet onClose={() => setSheet(null)} /></Show>
      <Show when={sheet() === 'help'}><HelpSheet onClose={() => setSheet(null)} /></Show>
      <Show when={toast()}><div class="toast" role="status">{toast()}</div></Show>
    </>
  )
}
