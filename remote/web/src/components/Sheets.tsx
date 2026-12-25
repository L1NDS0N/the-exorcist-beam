import { For, Show, createSignal } from 'solid-js'
import { api, type Action } from '../lib/api'
import { clock, countdown } from '../lib/format'
import { clockSkew, notify, scheduleRemaining, setState, state } from '../lib/store'
import { DPad, MainKeys, AppsRow, MoreKeys, type Handlers } from './Remote'
import { Touchpad } from './Touchpad'
import { Sheet } from './Sheet'
import { Icon } from './Icon'
import { Seg } from './Seg'
import { AsyncButton } from './AsyncButton'
import { createTypingQueue, diffInput } from '../lib/typing'
import type { RemoteKey } from '../lib/keymap'
import type { Page, PageDef } from '../lib/roles'

/** Gaveta de controle: botoes ou touchpad. */
export function ControlSheet(p: { onClose: () => void; on: Handlers; pad?: boolean }) {
  const [mode, setMode] = createSignal<'buttons' | 'pad'>(p.pad ? 'pad' : 'buttons')
  return (
    <Sheet title="Controle" onClose={p.onClose}>
      <Seg label="Modo do controle" value={mode()} onPick={setMode} items={[['buttons', 'Botões'], ['pad', 'Touchpad']]} />
      <Show when={mode() === 'buttons'} fallback={<Touchpad />}>
        <DPad />
      </Show>
      <MainKeys />
      <AppsRow />
      <MoreKeys on={{ ...p.on, touchpad: () => setMode('pad') }} />
    </Sheet>
  )
}

/** Digitar no projetor. */
export function TextSheet(p: { onClose: () => void }) {
  // Tempo real: cada letra (e cada apagar) vai ao projetor enquanto digita.
  // O teclado do celular (IME) nem sempre manda keydown, por isso o diff no evento input.
  let input!: HTMLInputElement
  let last = ''
  let warned = false
  const q = createTypingQueue(undefined, () => { if (!warned) { warned = true; notify('Não deu para enviar ao projetor') } })
  const onInput = () => {
    if (composing) return
    const ops = diffInput(last, input.value)
    last = input.value
    if (ops.length) q.push(...ops)
  }
  let composing = false
  const keys: Record<string, RemoteKey> = { ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right' }
  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'Escape') return p.onClose()
    if (e.key === 'Enter') { e.preventDefault(); q.push({ t: 'key', k: 'enter' }); input.value = ''; last = ''; return }
    // Backspace com o campo vazio ainda apaga no projetor
    if (e.key === 'Backspace' && !input.value) { e.preventDefault(); q.push({ t: 'del', n: 1 }); return }
    const k = keys[e.key]
    if (k && !input.value) { e.preventDefault(); q.push({ t: 'key', k }) }
  }
  const enter = () => { q.push({ t: 'key', k: 'enter' }); input.value = ''; last = ''; input.focus() }
  const del = () => { if (input.value) { input.value = Array.from(input.value).slice(0, -1).join(''); onInput() } else q.push({ t: 'del', n: 1 }); input.focus() }
  return (
    <Sheet title="Digitar no projetor" onClose={p.onClose}>
      <input ref={input} autofocus placeholder="the boys" aria-label="Texto para o projetor" maxlength={500} style={{ width: '100%' }}
        autocomplete="off" autocapitalize="off" spellcheck={false}
        onInput={onInput} onKeyDown={onKeyDown}
        onCompositionStart={() => { composing = true }} onCompositionEnd={() => { composing = false; onInput() }} />
      <div class="keys" style={{ 'grid-template-columns': 'repeat(2, minmax(0, 1fr))' }}>
        <button data-tip="Apagar" aria-label="Apagar" onClick={del}><Icon name="backspace" /></button>
        <button class="with-icon" onClick={enter}><Icon name="enter" /> Enter</button>
      </div>
      <p class="hint">Cada letra vai na hora para o campo selecionado no projetor (ex.: busca do Flow ou do Prime). Com o campo vazio, as setas e o apagar vão direto ao projetor.</p>
    </Sheet>
  )
}

const actionInfo: { id: Action; label: string; icon: 'pause' | 'bulbOff' | 'power' }[] = [
  { id: 'pause', label: 'Pausar o vídeo', icon: 'pause' },
  { id: 'sleep', label: 'Apagar a luz', icon: 'bulbOff' },
  { id: 'poweroff', label: 'Desligar o aparelho', icon: 'power' },
]

/** Programador: "daqui a X, fazer Y", ou "Agora" (minutos = 0): roda na hora. Desligar nunca roda na hora. */
/** "Mais" da barra do celular: as telas que não couberam nela e o programador. */
export function MoreSheet(p: { pages: PageDef[]; current: Page; onPage: (id: Page) => void; onSchedule?: () => void; onClose: () => void }) {
  return (
    <Sheet title="Mais" onClose={p.onClose}>
      <div class="opts">
        <For each={p.pages}>{(x) => (
          <button class={p.current === x.id ? 'opt on' : 'opt'} aria-current={p.current === x.id ? 'page' : undefined} onClick={() => p.onPage(x.id)}><Icon name={x.icon} /> {x.label}</button>
        )}</For>
        <Show when={p.onSchedule}><button class="opt" onClick={() => p.onSchedule!()}><Icon name="clock" /> Programar</button></Show>
      </div>
    </Sheet>
  )
}

export function ScheduleSheet(p: { onClose: () => void }) {
  const [actions, setActions] = createSignal<Action[]>(['pause', 'sleep'])
  const [minutes, setMinutes] = createSignal(60)
  const [custom, setCustom] = createSignal('')
  const toggle = (a: Action) => setActions((s) => (s.includes(a) ? s.filter((x) => x !== a) : [...s, a]))
  const mins = () => (custom() ? Number(custom()) : minutes())
  const now = () => !custom() && minutes() === 0
  const valid = () => actions().length > 0 && (now() ? !actions().includes('poweroff') : mins() >= 1 && mins() <= 1440)
  const at = () => new Date(Date.now() + clockSkew() + mins() * 60000)

  const submit = async () => {
    if (!valid()) return notify(now() ? 'Agora: escolha pausar e/ou apagar a luz (desligar só programado)' : 'Escolha ao menos uma ação e um tempo entre 1 e 1440 min')
    if (now()) {
      try {
        for (const a of actions()) await api.key(a as RemoteKey)
        notify('Feito')
        p.onClose()
      } catch { notify('Não deu para executar') }
      return
    }
    try {
      const job = await api.schedule(actions(), Math.round(mins() * 60))
      setState((s) => (s ? { ...s, schedule: job } : s))
      notify(`Programado para ${clock(new Date(job.at))}`)
      p.onClose()
    } catch { notify('Não deu para programar') }
  }
  const cancel = async () => {
    await api.cancelSchedule().catch(() => {})
    setState((s) => (s ? { ...s, schedule: null } : s))
    notify('Programação cancelada')
  }

  return (
    <Sheet title="Programar" onClose={p.onClose}>
      <Show when={state()?.schedule}>
        <div class="card" style={{ 'flex-direction': 'row', 'align-items': 'center' }}>
          <Icon name="clock" />
          <span class="grow">Ativo: faltam {countdown(scheduleRemaining() ?? 0)}</span>
          <button class="danger" style={{ background: 'none' }} onClick={cancel}>Cancelar</button>
        </div>
      </Show>
      <span class="hint">O que fazer</span>
      <div class="opts">
        <For each={actionInfo}>
          {(a) => (
            <button class={`opt ${actions().includes(a.id) ? 'on' : ''}`} aria-pressed={String(actions().includes(a.id)) as 'true' | 'false'} onClick={() => toggle(a.id)}>
              <Icon name={a.icon} /> {a.label} <span class="tick"><Icon name="check" /></span>
            </button>
          )}
        </For>
      </div>
      <Show when={actions().includes('poweroff')}>
        <p class="hint">Desligado, o painel não alcança o projetor. Para ligar de novo, use o botão do aparelho ou o controle.</p>
      </Show>
      <span class="hint">Quando</span>
      <div class="grid3">
        <button class={now() ? 'on' : ''} data-testid="schedule-now" onClick={() => { setCustom(''); setMinutes(0) }}>Agora</button>
        <For each={[15, 30, 60, 90, 120, 180]}>
          {(m) => (
            <button class={!custom() && minutes() === m ? 'on' : ''} onClick={() => { setCustom(''); setMinutes(m) }}>
              {m < 60 ? `${m} min` : `${m / 60} h`.replace('.5', 'h30').replace(' hh', 'h')}
            </button>
          )}
        </For>
      </div>
      <input type="number" min="1" max="1440" inputmode="numeric" placeholder="Outro tempo, em minutos" aria-label="Minutos personalizados"
        value={custom()} onInput={(e) => setCustom(e.currentTarget.value)} />
      <Show when={now() && actions().includes('poweroff')}>
        <p class="hint">Desligar não roda na hora; escolha um tempo.</p>
      </Show>
      <AsyncButton class="primary" run={submit} disabled={!valid()}>{now() ? 'Executar agora' : `Programar para ${clock(at())}`}</AsyncButton>
    </Sheet>
  )
}

/** Atalhos de teclado (PC). */
export function HelpSheet(p: { onClose: () => void }) {
  const rows: [string, string][] = [
    ['← ↑ → ↓', 'Navegar'], ['Enter', 'OK'], ['Esc / Backspace', 'Voltar'], ['H', 'Home'], ['M', 'Menu'],
    ['Espaço', 'Pausar / continuar'], ['+ / −', 'Volume'], ['0', 'Mudo'], ['T', 'Digitar no projetor'], ['V', 'Comando de voz'], ['F (segurar)', 'Falar no projetor'], ['?', 'Esta ajuda'],
  ]
  return (
    <Sheet title="Atalhos de teclado" onClose={p.onClose}>
      <For each={rows}>{(r) => <div class="kv"><span class="kbd">{r[0]}</span><span class="muted">{r[1]}</span></div>}</For>
    </Sheet>
  )
}
