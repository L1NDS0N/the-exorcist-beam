import { For, Show, createSignal, onSettled } from 'solid-js'
import { api, type AppInfo } from '../lib/api'
import { press, notify, shortcuts } from '../lib/store'
import { catalog, type ShortcutId } from '../lib/shortcuts'
import { Icon } from './Icon'
import { listen, listening } from '../lib/voice'

/** D-pad circular do controle. */
export function DPad() {
  return (
    <div class="dpad" role="group" aria-label="Direcional">
      <button data-tip="Cima" class="u" aria-label="Cima" onClick={() => press('up')}><Icon name="up" /></button>
      <button data-tip="Baixo" class="d" aria-label="Baixo" onClick={() => press('down')}><Icon name="down" /></button>
      <button data-tip="Esquerda" class="l" aria-label="Esquerda" onClick={() => press('left')}><Icon name="left" /></button>
      <button data-tip="Direita" class="r" aria-label="Direita" onClick={() => press('right')}><Icon name="right" /></button>
      <button data-tip="OK" class="ok" aria-label="OK" onClick={() => press('ok')}>OK</button>
    </div>
  )
}

/** Fluxo principal do controle, em destaque: voltar, home, play/pausa e volume. */
export function MainKeys() {
  return (
    <div class="keys main-keys">
      <button data-tip="Voltar" aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
      <button data-tip="Home" aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
      <button data-tip="Pausar" class="lilac" aria-label="Pausar" onClick={() => press('playpause')}><Icon name="pause" /></button>
      <button data-tip="Diminuir volume" aria-label="Diminuir volume" onClick={() => press('voldown')}><Icon name="volDown" /></button>
      <button data-tip="Aumentar volume" aria-label="Aumentar volume" onClick={() => press('volup')}><Icon name="volUp" /></button>
    </div>
  )
}

export type Handlers = { keyboard: () => void; touchpad: () => void; schedule: () => void }

/** Atalhos secundarios (configuraveis em Config), menores e separados do fluxo principal. */
export function MoreKeys(p: { on: Handlers }) {
  const run = async (id: ShortcutId) => {
    switch (id) {
      case 'keyboard': return p.on.keyboard()
      case 'touchpad': return p.on.touchpad()
      case 'schedule': return p.on.schedule()
      case 'mute': return press('mute')
      case 'menu': return press('menu')
      case 'mic': return listen()
      default:
        try { await api.action(id) } catch { notify('Não deu para abrir no projetor') }
    }
  }
  return (
    <Show when={shortcuts().length > 0}>
      <div class="more" role="group" aria-label="Atalhos">
        <For each={shortcuts()}>{(id) => (
          <button aria-label={catalog[id].label} data-tip={catalog[id].label} onClick={() => run(id)}>
            <Icon name={catalog[id].icon} /><span>{id === 'mic' && listening() ? 'Ouvindo…' : catalog[id].label}</span>
          </button>
        )}</For>
      </div>
    </Show>
  )
}

const [apps, setApps] = createSignal<AppInfo[] | null>(null)
let loading = false

/** Fileira de apps: mais usados primeiro (padrao quando ainda nao ha historico). Carrega uma vez, sem polling. */
export function AppsRow(p: { max?: number }) {
  onSettled(() => {
    if (apps() || loading) return
    loading = true
    api.apps().then(setApps).catch(() => setApps([])).finally(() => { loading = false })
  })
  const open = async (a: AppInfo) => {
    try { await api.openApp(a.package); notify(`Abrindo ${a.label}`) } catch { notify(`Não deu para abrir ${a.label}`) }
  }
  return (
    <Show when={(apps() ?? []).length > 0}>
      <div class="apps-row" role="group" aria-label="Apps">
        <For each={(apps() ?? []).slice(0, p.max ?? 8)}>{(a) => (
          <button class="app" onClick={() => open(a)} data-tip={a.label} data-testid="app">
            <img src={`/api/apps/${a.package}/icon`} alt="" loading="lazy" width="40" height="40" />
            <span>{a.label}</span>
          </button>
        )}</For>
      </div>
    </Show>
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
