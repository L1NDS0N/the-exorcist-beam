import { For, Show, createEffect, createSignal, lazy, onCleanup } from 'solid-js'
import { aiKey, aiStep, moods } from '../../lib/aiplayer'
import { loadConfig } from '../../lib/assistant'
import { AIHttpError, describe } from '../../lib/aikeys'
import { Breaker, LineMemory, TalkGate, fallbackMove, isQuota, loadTalk, retryAfterMs, saveTalk, talkLevels, type Talk } from '../../lib/aibudget'
import { AIPicker } from '../AssistantSettings'
import type { AIMood, RoomState } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { notify } from '../../lib/store'
import { CardHead } from '../CardHead'
import { ChatBubble } from '../ChatBubble'
import { Chunk } from '../Lazy'
import { Icon } from '../Icon'
import { Face } from './Telao'

// a gaveta de reações (emojis, memes, sons) só baixa quando alguém abre
const ReactPicker = lazy(() => import('./ReactPicker'), { export: 'ReactPicker' })

/** Chat da sala e botão de reações, no pé do celular (#68). */
export function RoomSocial(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const [open, setOpen] = createSignal(false)
  const [picker, setPicker] = createSignal(false)
  const mine = () => s().players.find((x) => x.id === s().you)
  const who = (id: string) => s().players.find((x) => x.id === id)
  // cor do nome: a do jogador (#104) ou uma fixa sorteada pelo nome
  const tint = (id: string) => {
    const pl = who(id)
    if (pl?.color) return pl.color
    let h = 0
    for (const c of pl?.name ?? id) h = (h * 31 + c.codePointAt(0)!) >>> 0
    return `hsl(${h % 360} 75% 72%)`
  }
  const [draft, setDraft] = createSignal('')
  let box!: HTMLInputElement
  const send = (e: Event) => {
    e.preventDefault()
    const text = box.value.trim()
    if (!text) return
    p.link.send({ type: 'chat', text })
    box.value = ''
    setDraft('')
  }
  const last = () => (s().chat ?? []).slice(open() ? -30 : -2)
  return (
    <div class="g-social" data-testid="room-social">
      <Show when={(s().chat ?? []).length}>
        <ol class={`g-chatlog ${open() ? 'open' : ''}`} data-testid="room-chat" aria-live="polite" onClick={() => setOpen(!open())}>
          <For each={last()}>{(c) => <li class={c.kind ? 'g-chat-react' : ''}>
            <Face player={who(c.from) ?? { name: 'alguém' }} class="g-chat-face" />
            <div class="g-chat-body"><b style={{ color: tint(c.from) }}>{who(c.from)?.name ?? 'alguém'}</b> <ChatBubble m={c} /></div>
          </li>}</For>
        </ol>
      </Show>
      <form class="g-chatbar" onSubmit={send}>
        <button type="button" class="g-react-btn" data-tip="Reagir no telão" aria-label="Reagir no telão" data-testid="react-open" disabled={mine()?.muted}
          onClick={() => setPicker(true)}><Icon name="mood" /></button>
        <input ref={box} class="g-chat-input" maxlength={200} placeholder={mine()?.muted ? 'O anfitrião silenciou você' : 'Mensagem para a sala'} aria-label="Mensagem para a sala"
          disabled={mine()?.muted} enterkeyhint="send" autocomplete="off" data-testid="chat-input" onInput={(e) => setDraft(e.currentTarget.value)} />
        <button type="submit" class="g-send-btn" data-tip="Enviar" aria-label="Enviar" disabled={mine()?.muted || !draft().trim()}><Icon name="send" /></button>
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
          <label class="g-ai-talk">Falação da IA{' '}
            <select data-testid="ai-talk" value={talk()} onChange={(e) => { const t = e.currentTarget.value as Talk; saveTalk(t); setTalkSig(t) }}>
              <For each={talkLevels}>{(t) => <option value={t.id}>{t.label}</option>}</For>
            </select>
          </label>
          <p class="hint" style={{ margin: 0 }} data-testid="ai-calls">Chamadas à IA nesta sala: {aiCalls()}{simple() ? ' · modo simples (sem cota)' : ''}</p>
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

// chamadas à IA nesta sala (só o anfitrião vê) e falação escolhida neste navegador
const [aiCalls, setAiCalls] = createSignal(0)
const [simple, setSimple] = createSignal(false)
const [talk, setTalkSig] = createSignal<Talk>(loadTalk())

/**
 * Roda a IA no navegador do anfitrião: pensa quando o que ela vê muda, uma chamada por
 * vez e no máximo a cada 6 s. A jogada e a fala vão numa única chamada; a fala respeita a
 * "Falação da IA" e não se repete. Sem cota (429) ou com falhas seguidas, para de chamar
 * (backoff, Retry-After e disjuntor por partida) e joga no modo simples, sem chat.
 */
export function useAIPlayer(link: RoomLink) {
  let busy = false, lastAt = 0, timer: ReturnType<typeof setTimeout> | undefined, done = '', seenView = '', match = ''
  const gate = new TalkGate(), memory = new LineMemory(15), breaker = new Breaker(4)
  let warned = false
  const off = link.onAIError(() => { /* jogada recusada: a IA tenta de novo na próxima mudança */ })
  const send = (inner: object) => link.send({ type: 'as_ai', data: inner })
  const key = () => {
    const st = link.state()
    if (!st || !st.control || !st.aiMood || !loadConfig()) return ''
    // a própria fala da IA não a faz pensar de novo
    const lastFrom = st.chat?.at(-1)?.from
    return lastFrom === st.aiId ? aiKey({ ...st, chat: st.chat?.slice(0, -1) }) : aiKey(st)
  }
  const goSimple = (st: RoomState, moved: boolean, warn = true) => {
    if (warn && !warned) { warned = true; setSimple(true); notify('A IA ficou sem cota no provedor; ela vai jogar no modo simples') }
    if (moved) { const m = fallbackMove(st.game?.id, st.aiView as Record<string, unknown>); if (m) send({ type: 'act', ...m }) }
  }
  const run = async () => {
    timer = undefined
    const st = link.state() as RoomState | null
    const k = key()
    if (!st || !k || busy || k === done) return
    const wait = lastAt + 6000 - Date.now()
    if (wait > 0) { timer = setTimeout(run, wait); return }
    busy = true; lastAt = Date.now(); done = k
    const view = JSON.stringify([st.phase, st.game?.id, st.aiView])
    const changed = view !== seenView
    seenView = view
    // partida nova: zera o disjuntor
    const m = st.phase === 'playing' ? `${st.game?.id}` : ''
    if (m && m !== match) { breaker.reset(); warned = false; setSimple(false) }
    if (m) match = m
    if (changed) gate.progressed()
    const now = Date.now(), over = st.phase === 'over'
    const v = st.aiView as Record<string, unknown> | undefined
    const ctx = { now, phase: JSON.stringify([st.phase, st.game?.id, v?.phase, v?.round]), idle: !changed, over }
    const moved = changed && st.phase === 'playing'
    if (!breaker.canCall(now)) goSimple(st, moved, breaker.open)
    else {
      let spoke = false
      const canTalk = gate.allow({ ...ctx, talk: talk() })
      try {
        const called = await aiStep(st, (x) => { if (x.type === 'chat') spoke = true; send(x) }, undefined, undefined, { talk: canTalk, move: moved, memory })
        if (called) { setAiCalls((n) => n + 1); breaker.ok() }
        if (spoke) gate.spoke(ctx)
      } catch (e) {
        if (moved || canTalk) setAiCalls((n) => n + 1)
        const status = e instanceof AIHttpError ? e.status : 0
        breaker.fail(Date.now(), retryAfterMs(e instanceof AIHttpError ? e.retryAfter : undefined))
        if (isQuota(status) || breaker.open) goSimple(st, moved)
        else if (breaker.fails === 1) notify(`IA: ${(e as Error).message.slice(0, 120)}`)
      }
    }
    busy = false
    if (key() !== done && !timer) timer = setTimeout(run, 1000)
  }
  createEffect(key, (k) => { if (k && !timer) timer = setTimeout(run, 1500) })
  onCleanup(() => { off(); clearTimeout(timer) })
}
