import { For, Show, createSignal, lazy, onCleanup, onSettled } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { isTypingTarget, shortcutFor } from './lib/keymap'
import { countdown } from './lib/format'
import { api } from './lib/api'
import { guest, me, refreshMe } from './lib/auth'
import { notify, online, press, scheduleRemaining, setState, startPolling, state, toast } from './lib/store'
import { Ambient } from './components/Ambient'
import { Icon } from './components/Icon'
import { Logo } from './components/Logo'
import { Tiles } from './components/Tiles'
import { IrPowerButton, KeyHints, RemoteBlock, type Handlers } from './components/Remote'
import { ControlSheet, HelpSheet, ScheduleSheet, TextSheet } from './components/Sheets'
import { ChatButton, UserMenu } from './components/Chat'
import { startLive } from './lib/live'
import { listen } from './lib/voice'
import { canTalk, talkDown, talkUp } from './lib/talk'
import { startTelemetry } from './lib/telemetrydb'
import { screenTab, setScreenTab } from './lib/screen'
import { NowMini } from './components/NowPlaying'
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

/** Menus visíveis: "Usuários" só para administradores; Jogos, fora do modo convidado (não dá para abrir sala). */
const visiblePages = () => pages.filter((p) => (!p.admin || me()?.role === 'admin') && !(p.id === 'games' && guest()))

/** Papel, bloqueio e modo convidado podem ter mudado enquanto a aba estava escondida. */
const onVisible = () => { if (document.visibilityState === 'visible') refreshMe().catch(() => {}) }

/** PC: o controle lateral só existe (e só pede prints) em tela larga. */
const wideQuery = window.matchMedia('(min-width: 960px)')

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

  const [wide, setWide] = createSignal(wideQuery.matches)
  const onWide = () => setWide(wideQuery.matches)
  const openMirror = () => { setScreenTab('mirror'); setPage('mirror') }
  /** No "Ao vivo" a tela grande já está na frente: a miniatura some e não pede print. */
  const onLiveTab = () => page() === 'mirror' && screenTab() === 'mirror'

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
    else if (s.action === 'talk') { if (!e.repeat && canTalk && !guest()) talkDown() }
    else listen()
  }
  const onKeyUp = (e: KeyboardEvent) => { if (e.key === 'f' || e.key === 'F') talkUp() }
  onSettled(() => {
    window.addEventListener('keydown', onKey)
    window.addEventListener('keyup', onKeyUp)
    window.addEventListener('blur', talkUp)
    wideQuery.addEventListener('change', onWide)
    document.addEventListener('visibilitychange', onVisible)
    preloadPages()
  })
  const stop = startPolling()
  const stopLive = startLive()
  const stopTelemetry = me()?.role === 'admin' ? startTelemetry() : () => {}
  onCleanup(() => { stop(); stopLive(); stopTelemetry(); document.removeEventListener('visibilitychange', onVisible); window.removeEventListener('keydown', onKey); window.removeEventListener('keyup', onKeyUp); window.removeEventListener('blur', talkUp); wideQuery.removeEventListener('change', onWide) })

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
      default: return <Home on={on} onMirror={openMirror} />
    }
  }

  return (
    <>
      <Ambient />
      <Show when={!online()}>
        <div class="offline" role="status">Sem conexão com o projetor. Tentando de novo… <IrPowerButton /></div>
      </Show>
      <Show when={guest()}><div class="guest-bar" role="note">Modo convidado: controle, apps e mídia liberados</div></Show>
      <div class={page() === 'home' ? 'app no-aside' : 'app'}>
        <header class="top">
          <h1 class="brand-head"><Logo size={28} /> The Exorcist Beam</h1>
          <div style={{ display: 'flex', gap: '8px', 'align-items': 'center' }}>
            <Show when={scheduleRemaining() !== null}>
              <span class="pill lilac" data-testid="schedule-pill">
                <Icon name="clock" /> {countdown(scheduleRemaining() ?? 0)}
                <Show when={!guest()}><button data-tip="Cancelar programação" aria-label="Cancelar programação" onClick={cancelSchedule}><Icon name="close" /></button></Show>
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
          <Show when={!guest()}><button data-tip="Programar uma ação (apagar a luz, pausar, desligar)" onClick={() => setSheet('schedule')}><Icon name="clock" /> Programar</button></Show>
        </nav>

        <main class="main"><Chunk on={page() + room()}>{view()}</Chunk></main>

        <Show when={wide() && page() !== 'home'}>
          <aside class="aside" aria-label="Controle">
            <Show when={!onLiveTab()}><NowMini onOpen={openMirror} /></Show>
            <Tiles />
            <RemoteBlock on={on} />
            <KeyHints />
          </aside>
        </Show>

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

      <Show when={page() !== 'home'}>
        <button data-tip="Abrir controle" class="fab" aria-label="Abrir controle" onClick={() => setSheet('control')}><Icon name="gamepad" /></button>
      </Show>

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
