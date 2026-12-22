import { For, Show, createSignal, lazy, onCleanup, onSettled } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { isTypingTarget, shortcutFor } from './lib/keymap'
import { countdown } from './lib/format'
import { api } from './lib/api'
import { me } from './lib/auth'
import { notify, online, press, scheduleRemaining, setState, startPolling, state, toast } from './lib/store'
import { Ambient } from './components/Ambient'
import { Icon } from './components/Icon'
import { Logo } from './components/Logo'
import { Tiles } from './components/Tiles'
import { RemoteBlock, type Handlers } from './components/Remote'
import { ControlSheet, HelpSheet, ScheduleSheet, TextSheet } from './components/Sheets'
import { ChatButton, UserMenu } from './components/Chat'
import { startLive } from './lib/live'
import { listen } from './lib/voice'
import { startTelemetry } from './lib/telemetrydb'
import { Home } from './pages/Home'
import { Chunk } from './components/Lazy'
import type { IconName } from './lib/icons'

// Páginas sob demanda: o controle (Home) abre sem esperar o resto.
const Screen = lazy(() => import('./pages/Screen'), { export: 'Screen' })
const Monitor = lazy(() => import('./pages/Monitor'), { export: 'Monitor' })
const Apps = lazy(() => import('./pages/Apps'), { export: 'Apps' })
const Games = lazy(() => import('./pages/Games'), { export: 'Games' })
const Config = lazy(() => import('./pages/Config'), { export: 'Config' })
const Chats = lazy(() => import('./pages/Chats'), { export: 'Chats' })
const Profile = lazy(() => import('./pages/Profile'), { export: 'Profile' })
const Users = lazy(() => import('./pages/Users'), { export: 'Users' })
const Room = lazy(() => import('./pages/Room'), { export: 'Room' })
/** Depois que o controle abriu, baixa as páginas principais em segundo plano (ficam no cache do SW para uso offline). */
const preloadPages = () => {
  const go = () => [Screen, Monitor, Apps, Games, Config].forEach((c) => c.preload().catch(() => {}))
  if ('requestIdleCallback' in window) requestIdleCallback(go, { timeout: 4000 })
  else setTimeout(go, 1500)
}

type Page = 'home' | 'mirror' | 'monitor' | 'apps' | 'games' | 'config' | 'users' | 'chats' | 'profile'
type SheetName = 'control' | 'pad' | 'text' | 'schedule' | 'help' | null
const pages: { id: Page; label: string; icon: IconName; admin?: boolean }[] = [
  { id: 'home', label: 'Início', icon: 'home' },
  { id: 'mirror', label: 'Espelho', icon: 'cast' },
  { id: 'monitor', label: 'Monitor', icon: 'activity' },
  { id: 'apps', label: 'Apps', icon: 'apps' },
  { id: 'games', label: 'Jogos', icon: 'dice' },
  { id: 'config', label: 'Config', icon: 'settings' },
  { id: 'users', label: 'Usuários', icon: 'users', admin: true },
]

/** Menus visíveis: "Usuários" só para administradores. */
const visiblePages = () => pages.filter((p) => !p.admin || me()?.role === 'admin')

/** room: código da sala quando aberta em /sala/CODIGO (fica dentro do painel, na aba Jogos). */
export default function App(p: { room?: string } = {}) {
  const [room, setRoom] = createSignal(p.room ?? '')
  const [page, setPageRaw] = createSignal<Page>(p.room !== undefined ? 'games' : 'home')
  const setPage = (id: Page) => { // sair da sala pelo menu volta o endereço para o painel
    if (room()) { history.replaceState(null, '', '/'); setRoom('') }
    setPageRaw(id)
  }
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
    else listen()
  }
  onSettled(() => {
    window.addEventListener('keydown', onKey)
    preloadPages()
  })
  const stop = startPolling()
  const stopLive = startLive()
  const stopTelemetry = me()?.role === 'admin' ? startTelemetry() : () => {}
  onCleanup(() => { stop(); stopLive(); stopTelemetry(); window.removeEventListener('keydown', onKey) })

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
      case 'games': return room() ? <Room code={room()} shell /> : <Games />
      case 'config': return <Config />
      case 'chats': return <Chats />
      case 'profile': return <Profile />
      case 'users': return <Users />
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
            <ChatButton active={page() === 'chats'} onClick={() => setPage('chats')} />
            <UserMenu onProfile={() => setPage('profile')} />
          </div>
        </header>

        <nav class="side" aria-label="Seções">
          <For each={visiblePages()}>
            {(p) => (
              <button aria-current={page() === p.id ? 'page' : undefined} onClick={() => setPage(p.id)}>
                <Icon name={p.icon} /> {p.label}
              </button>
            )}
          </For>
          <button data-tip="Programar uma ação (apagar a luz, pausar, desligar)" onClick={() => setSheet('schedule')}><Icon name="clock" /> Programar</button>
        </nav>

        <main class="main"><Chunk on={page() + room()}>{view()}</Chunk></main>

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
          <For each={visiblePages()}>
            {(p) => (
              <button aria-current={page() === p.id ? 'page' : undefined} onClick={() => setPage(p.id)}>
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
      <Show when={sheet() === 'help'}><HelpSheet onClose={() => setSheet(null)} /></Show>
      <Show when={toast()}><div class="toast" role="status">{toast()}</div></Show>
    </>
  )
}
