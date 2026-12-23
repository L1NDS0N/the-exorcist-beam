import { For, Show, createSignal } from 'solid-js'
import { api, type AppInfo } from '../lib/api'
import { press, notify, shortcuts, online } from '../lib/store'
import { hasIr, nativeBridge } from '../lib/share'
import { useSWR } from '../lib/swr'
import { allowed, catalog, type ShortcutId } from '../lib/shortcuts'
import { guest } from '../lib/auth'
import { MediaCard } from './MediaCard'
import { Icon } from './Icon'
import { AsyncButton } from './AsyncButton'
import { listen, listening } from '../lib/voice'

/** D-pad circular do controle. */
export function DPad() {
  return (
    <div class="dpad" role="group" aria-label="Direcional">
      <button data-tip="Cima" class="u" aria-label="Cima" onClick={() => press('up')}><Icon name="up" /></button>
      <button data-tip="Baixo" class="d" aria-label="Baixo" onClick={() => press('down')}><Icon name="down" /></button>
      <button data-tip="Esquerda" class="l" aria-label="Esquerda" onClick={() => press('left')}><Icon name="left" /></button>
      <button data-tip="Direita" class="r" aria-label="Direita" onClick={() => press('right')}><Icon name="right" /></button>
      <button class="ok" aria-label="OK" onClick={() => press('ok')}>OK</button>
    </div>
  )
}

/** "Ligar projetor" pelo infravermelho do celular: so no app com emissor; o app confirma antes (POWER alterna). */
export function IrPowerButton() {
  return (
    <Show when={hasIr()}>
      <span data-tip={online() ? 'O projetor já está ligado' : undefined}>
        <button type="button" class="ir-power" data-testid="ir-power" disabled={online()} onClick={() => nativeBridge()?.irPower?.()}>
          <Icon name="power" /> Ligar projetor (infravermelho)
        </button>
      </span>
    </Show>
  )
}

/** Fluxo principal do controle, em destaque: voltar, home e volume. Midia so no card "Tocando agora". */
export function MainKeys() {
  return (
    <>
    <div class="keys main-keys" style={{ 'grid-template-columns': 'repeat(4, minmax(0, 1fr))' }}>
      <button data-tip="Voltar" aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
      <button data-tip="Home" aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
      <button data-tip="Diminuir volume" aria-label="Diminuir volume" onClick={() => press('voldown')}><Icon name="volDown" /></button>
      <button data-tip="Aumentar volume" aria-label="Aumentar volume" onClick={() => press('volup')}><Icon name="volUp" /></button>
    </div>
    <MediaCard />
    </>
  )
}

export type Handlers = { keyboard: () => void; touchpad: () => void; schedule: () => void }

/** Atalhos secundarios (configuraveis em Config), menores e separados do fluxo principal. */
/** Luz apagada por este painel (tela preta; o sistema segue no ar). Só local: não consulta o projetor. */
const [lightOff, setLightOff] = createSignal(false)

export function MoreKeys(p: { on: Handlers }) {
  const run = async (id: ShortcutId) => {
    switch (id) {
      case 'keyboard': return p.on.keyboard()
      case 'touchpad': return p.on.touchpad()
      case 'schedule': return p.on.schedule()
      case 'mute': return press('mute')
      case 'menu': return press('menu')
      case 'light': { // apagar/acender na hora; nunca desliga nem suspende
        const off = !lightOff()
        press(off ? 'sleep' : 'wakeup')
        setLightOff(off)
        return notify(off ? 'Apagando a luz' : 'Acendendo a luz')
      }
      case 'mic': return listen()
      default:
        try { await api.action(id) } catch (e) { notify(`Não deu para abrir no projetor: ${e instanceof Error ? e.message.trim() : e}`) }
    }
  }
  const list = () => allowed(shortcuts(), guest())
  return (
    <Show when={list().length > 0}>
      <div class="more" role="group" aria-label="Atalhos">
        <For each={list()}>{(id) => (
          <button aria-label={catalog[id].label} onClick={() => run(id)}>
            <Icon name={id === 'light' && lightOff() ? 'bulb' : catalog[id].icon} /><span>{id === 'mic' && listening() ? 'Ouvindo…' : id === 'light' && lightOff() ? 'Acender' : catalog[id].label}</span>
          </button>
        )}</For>
      </div>
    </Show>
  )
}

/** Atalhos de apps: mais usados primeiro (padrao quando ainda nao ha historico). Fileira rolavel ou grade (Inicio). Sem polling. */
export function AppsRow(p: { max?: number; grid?: boolean }) {
  const max = () => p.max ?? 8
  const apps = useSWR('apps', api.apps, { persist: true })
  const open = async (a: AppInfo) => {
    try { await api.openApp(a.package); notify(`Abrindo ${a.label}`) } catch (e) { notify(`Não deu para abrir ${a.label}: ${e instanceof Error ? e.message.trim() : e}`) }
  }
  return (
    <Show when={(apps.data() ?? []).length > 0} fallback={
      <Show when={!apps.data() && apps.error()} fallback={
        <Show when={!apps.data()}>
        <div class={p.grid ? 'apps-row grid' : 'apps-row'} aria-busy="true" aria-label="Carregando apps">
          <For each={Array.from({ length: max() })}>{() => <span class="app-tap skeleton"><span class="sk sk-ic" /><span class="sk sk-line" /></span>}</For>
        </div>
        </Show>
      }>
        <p class="hint" role="status" data-testid="apps-erro">Não deu para carregar os apps · <AsyncButton class="ghost" run={() => apps.revalidate()} disabled={apps.loading()}>Tentar de novo</AsyncButton></p>
      </Show>
    }>
      <div class={p.grid ? 'apps-row grid' : 'apps-row'} role="group" aria-label="Apps">
        <For each={apps.data()!.slice(0, max())}>{(a) => (
          <button class="app-tap" onClick={() => open(a)} data-testid="app">
            <img src={`/api/apps/${a.package}/icon`} alt="" loading="lazy" width="40" height="40" onError={(e) => { e.currentTarget.style.visibility = 'hidden' }} />
            <span>{a.label}</span>
          </button>
        )}</For>
      </div>
    </Show>
  )
}

/** Lembrete dos atalhos de teclado (so no PC). */
export function KeyHints() {
  return (
    <div class="shortcuts pc-only">
      <span><span class="kbd">←↑→↓</span> navegar</span><span><span class="kbd">Enter</span> OK</span>
      <span><span class="kbd">Esc</span> voltar</span><span><span class="kbd">T</span> digitar</span>
      <span><span class="kbd">?</span> todos os atalhos</span>
    </div>
  )
}

/** Controle completo na ordem: direcional, principais, apps, atalhos. */
export function RemoteBlock(p: { on: Handlers; pad?: boolean }) {
  return (
    <>
      <Show when={!p.pad}><DPad /></Show>
      <MainKeys />
      <AppsRow />
      <MoreKeys on={p.on} />
    </>
  )
}
