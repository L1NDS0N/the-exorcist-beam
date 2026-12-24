import { For, Show, createSignal, lazy, onCleanup, onSettled } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { isKeyboardFocus, isTypingTarget, shortcutFor } from './lib/keymap'
import { countdown } from './lib/format'
import { api } from './lib/api'
import { guest, mayTalk, me, refreshMe } from './lib/auth'
import { asideOn, notify, online, press, scheduleRemaining, setState, startPolling, toast, setAsideOn } from './lib/store'
import { Ambient } from './components/Ambient'
import { Icon } from './components/Icon'
import { Logo } from './components/Logo'
import { Tiles } from './components/Tiles'
import { IrPowerButton, KeyHints, RemoteBlock, type Handlers } from './components/Remote'
import { ChatButton, UserMenu } from './components/Chat'
import { startLive } from './lib/live'
import { listen } from './lib/voice'
import { canTalk, talkDown, talkUp } from './lib/talk'
import { startTelemetry } from './lib/telemetrydb'
import { screenTab, setScreenTab } from './lib/screen'
import { NowMini } from './components/NowPlaying'
import { Home } from './pages/Home'
import { Chunk } from './components/Lazy'
import { barPages, safePage, visiblePages as pagesFor } from './lib/roles'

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
// Gavetas (controle, teclado, programar, ajuda): só baixam quando abrem.
const ControlSheet = lazy(() => import('./components/Sheets'), { export: 'ControlSheet' })
const TextSheet = lazy(() => import('./components/Sheets'), { export: 'TextSheet' })
const ScheduleSheet = lazy(() => import('./components/Sheets'), { export: 'ScheduleSheet' })
const MoreSheet = lazy(() => import('./components/Sheets'), { export: 'MoreSheet' })
const HelpSheet = lazy(() => import('./components/Sheets'), { export: 'HelpSheet' })
/** Depois que o controle abriu, baixa as páginas principais em segundo plano (ficam no cache do SW para uso offline). */
const preloadPages = () => {
  const go = () => [ControlSheet, Screen, Monitor, Apps, Games, Config].forEach((c) => c.preload().catch(() => {}))
  if ('requestIdleCallback' in window) requestIdleCallback(go, { timeout: 4000 })
  else setTimeout(go, 1500)
}

type Page = Parameters<typeof safePage>[0]
type SheetName = 'control' | 'pad' | 'text' | 'schedule' | 'help' | 'more' | null
const isAdmin = () => me()?.role === 'admin'
/** Menus por papel (lib/roles): gerência nem aparece para o usuário comum; Jogos, fora do modo convidado. */
const visiblePages = () => pagesFor(isAdmin()).filter((p) => !(p.id === 'games' && guest()))

const phoneBar = () => barPages(visiblePages())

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
    setPageRaw(safePage(id, isAdmin()))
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
    const el = document.activeElement
    if (el?.closest('[aria-modal="true"]')) return // janela aberta: as setas são dela, não do projetor
    if (isTypingTarget(el) || ((e.key === 'Enter' || e.key === ' ') && isKeyboardFocus(el))) return
    const s = shortcutFor(e)
    if (!s) return
    e.preventDefault()
    if (s.kind === 'key') press(s.key)
    else if (s.action === 'type') setSheet('text')
    else if (s.action === 'help') setSheet('help')
    else if (s.action === 'talk') { if (!e.repeat && canTalk && mayTalk() && !guest()) talkDown() }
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
    switch (safePage(page(), isAdmin())) {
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
      <div class={page() === 'home' || !asideOn() ? 'app no-aside' : 'app'}>
        <header class="top">
          <h1 class="brand-head"><Logo size={28} /> The Exorcist Beam</h1>
          <div style={{ display: 'flex', gap: '8px', 'align-items': 'center' }}>
            <Show when={scheduleRemaining() !== null}>
              <span class="pill lilac" data-testid="schedule-pill">
                <Icon name="clock" /> {countdown(scheduleRemaining() ?? 0)}
                <Show when={!guest()}><button data-tip="Cancelar programação" aria-label="Cancelar programação" onClick={cancelSchedule}><Icon name="close" /></button></Show>
              </span>
            </Show>
            <Show when={wide() && page() !== 'home'}>
              <button class="icon-btn" aria-label="Controle ao lado" aria-pressed={asideOn() ? 'true' : 'false'} data-tip={asideOn() ? 'Esconder o controle' : 'Mostrar o controle'} onClick={() => setAsideOn(!asideOn())}><Icon name="sidebar" /></button>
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

        <Show when={wide() && asideOn() && page() !== 'home'}>
          <aside class="aside" aria-label="Controle">
            <Show when={!onLiveTab()}><NowMini onOpen={openMirror} /></Show>
            <Tiles />
            <RemoteBlock on={on} />
            <KeyHints />
          </aside>
        </Show>

        <nav class="nav" aria-label="Seções">
          <For each={phoneBar().bar}>
            {(p) => (
              <button aria-current={page() === p.id ? 'page' : undefined} onClick={() => setPage(p.id)}>
                <Icon name={p.icon} /><span>{p.label}</span>
              </button>
            )}
          </For>
          <Show when={phoneBar().more.length}>
            <button aria-current={phoneBar().more.some((x) => x.id === page()) ? 'page' : undefined} aria-haspopup="dialog" onClick={() => setSheet('more')}>
              <Icon name="dots" /><span>Mais</span>
            </button>
          </Show>
        </nav>
      </div>

      <Show when={page() !== 'home'}>
        <button data-tip="Abrir controle" class="fab" aria-label="Abrir controle" onClick={() => setSheet('control')}><Icon name="gamepad" /></button>
      </Show>

      <Chunk fallback={<Show when={sheet()}><div class="sheet skeleton" aria-busy="true" /></Show>}>
        <Show when={sheet() === 'control' || sheet() === 'pad'}>
          <ControlSheet onClose={() => setSheet(null)} on={on} pad={sheet() === 'pad'} />
        </Show>
        <Show when={sheet() === 'text'}><TextSheet onClose={() => setSheet(null)} /></Show>
        <Show when={sheet() === 'schedule'}><ScheduleSheet onClose={() => setSheet(null)} /></Show>
        <Show when={sheet() === 'more'}>
          <MoreSheet pages={phoneBar().more} current={page()} onPage={(id) => { setSheet(null); setPage(id) }} onSchedule={guest() ? undefined : () => setSheet('schedule')} onClose={() => setSheet(null)} />
        </Show>
        <Show when={sheet() === 'help'}><HelpSheet onClose={() => setSheet(null)} /></Show>
      </Chunk>
      <Show when={toast()}><div class="toast" role="status">{toast()}</div></Show>
    </>
  )
}
