import { For, Show, createEffect, createSignal, lazy, onCleanup } from 'solid-js'
import { aiKey, aiStep, moods } from '../../lib/aiplayer'
import { loadConfig } from '../../lib/assistant'
import { describe } from '../../lib/aikeys'
import { AIPicker } from '../AssistantSettings'
import type { AIMood, RoomState } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { notify } from '../../lib/store'
import { CardHead } from '../CardHead'
import { ChatBubble } from '../ChatBubble'
import { Chunk } from '../Lazy'
import { Icon } from '../Icon'

// a gaveta de reações (emojis, memes, sons) só baixa quando alguém abre
const ReactPicker = lazy(() => import('./ReactPicker'), { export: 'ReactPicker' })

/** Chat da sala e botão de reações, no pé do celular (#68). */
export function RoomSocial(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const [open, setOpen] = createSignal(false)
  const [picker, setPicker] = createSignal(false)
  const mine = () => s().players.find((x) => x.id === s().you)
  const nameOf = (id: string) => s().players.find((x) => x.id === id)?.name ?? 'alguém'
  let box!: HTMLInputElement
  const send = (e: Event) => {
    e.preventDefault()
    const text = box.value.trim()
    if (!text) return
    p.link.send({ type: 'chat', text })
    box.value = ''
  }
  const last = () => (s().chat ?? []).slice(open() ? -30 : -2)
  return (
    <div class="g-social" data-testid="room-social">
      <Show when={(s().chat ?? []).length}>
        <ol class={`g-chatlog ${open() ? 'open' : ''}`} data-testid="room-chat" aria-live="polite" onClick={() => setOpen(!open())}>
          <For each={last()}>{(c) => <li class={c.kind ? 'g-chat-react' : ''}><b>{nameOf(c.from)}</b> <ChatBubble m={c} /></li>}</For>
        </ol>
      </Show>
      <form class="g-chatbar" onSubmit={send}>
        <button type="button" class="g-react-btn" data-tip="Reagir no telão" aria-label="Reagir no telão" data-testid="react-open" disabled={mine()?.muted}
          onClick={() => setPicker(true)}><Icon name="mood" /></button>
        <input ref={box} maxlength={200} placeholder={mine()?.muted ? 'O anfitrião silenciou você' : 'Mensagem para a sala'} aria-label="Mensagem para a sala"
          disabled={mine()?.muted} enterkeyhint="send" autocomplete="off" data-testid="chat-input" />
        <button type="submit" data-tip="Enviar" aria-label="Enviar" disabled={mine()?.muted}><Icon name="send" /></button>
      </form>
      <Show when={picker()}>
        <Chunk fallback={<div class="sheet skeleton" aria-busy="true" />}><ReactPicker link={p.link} onClose={() => setPicker(false)} /></Chunk>
      </Show>
    </div>
  )
}

/** Anfitrião: liga a IA configurada neste navegador e escolhe a personalidade. */
export function AIPanel(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const cfg = loadConfig()
  const on = () => !!s().aiMood
  const set = (v: boolean, mood?: AIMood) => p.link.send({ type: 'ai', data: { on: v, mood: mood ?? s().aiMood ?? 'zoeira' } })
  return (
    <section class="card g-card" data-testid="ai-panel">
      <CardHead title="Jogar com a IA" icon="robot" info="A IA entra como jogadora, joga e comenta no chat. Usa a IA configurada no Assistente deste navegador; a chave não sai daqui, e as chamadas saem deste celular." />
      <Show when={cfg} fallback={<p class="hint" style={{ margin: 0 }}>Configure uma IA no painel, em <b>Apps › IA</b>, para ligar este modo.</p>}>
        <label class="g-ai-toggle"><input type="checkbox" checked={on()} data-testid="ai-toggle" onChange={(e) => set(e.currentTarget.checked)} /> IA na sala ({describe(cfg!)})</label>
        <AIPicker />
        <Show when={on()}>
          <div class="g-ai-moods" role="group" aria-label="Personalidade da IA">
            <For each={moods}>{(m) => (
              <button class="opt" aria-pressed={String(s().aiMood === m.id) as 'true' | 'false'} onClick={() => set(true, m.id)}><b>{m.label}</b> <span class="hint">{m.about}</span></button>
            )}</For>
          </div>
        </Show>
      </Show>
    </section>
  )
}

/**
 * Roda a IA no navegador do anfitrião: pensa quando o que ela vê muda, uma chamada por
 * vez e no máximo a cada 6 s (sem gastar a cota nem travar o celular).
 */
export function useAIPlayer(link: RoomLink) {
  let busy = false, lastAt = 0, timer: ReturnType<typeof setTimeout> | undefined, done = ''
  const off = link.onAIError(() => { /* jogada recusada: a IA tenta de novo na próxima mudança */ })
  const send = (inner: object) => link.send({ type: 'as_ai', data: inner })
  const key = () => {
    const st = link.state()
    if (!st || !st.control || !st.aiMood || !loadConfig()) return ''
    // a própria fala da IA não a faz pensar de novo
    const lastFrom = st.chat?.at(-1)?.from
    return lastFrom === st.aiId ? aiKey({ ...st, chat: st.chat?.slice(0, -1) }) : aiKey(st)
  }
  const run = async () => {
    timer = undefined
    const st = link.state() as RoomState | null
    const k = key()
    if (!st || !k || busy || k === done) return
    const wait = lastAt + 6000 - Date.now()
    if (wait > 0) { timer = setTimeout(run, wait); return }
    busy = true; lastAt = Date.now(); done = k
    try { await aiStep(st, send) } catch (e) { notify(`IA: ${(e as Error).message.slice(0, 120)}`) }
    busy = false
    if (key() !== done && !timer) timer = setTimeout(run, 1000)
  }
  createEffect(key, (k) => { if (k && !timer) timer = setTimeout(run, 1500) })
  onCleanup(() => { off(); clearTimeout(timer) })
}
