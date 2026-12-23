import { For, Show, createEffect, createMemo, createSignal, lazy, onCleanup } from 'solid-js'
import { Avatar } from '../components/Avatar'
import { CardHead } from '../components/CardHead'
import { ChatBubble } from '../components/ChatBubble'
import { OnlineList } from '../components/Chat'
import { Icon } from '../components/Icon'
import { Chunk } from '../components/Lazy'
import { me } from '../lib/auth'
import { conversations, convOf, reactions } from '../lib/chat'
import { clock } from '../lib/format'
import { liveOn, messages, onlineUsers, send, setOpenConv, unreadBy } from '../lib/live'
import { profileApi, shown, type Person } from '../lib/profile'
import { useSWR } from '../lib/swr'

// a gaveta de reações (a mesma das salas de jogo) só baixa quando alguém abre
const ChatReactPicker = lazy(() => import('../components/ChatReactPicker'), { export: 'ChatReactPicker' })

/** Página de Chats: lista de conversas (global + privadas) e a conversa aberta. */
export function Chats() {
  const ppl = useSWR<Person[]>('people', profileApi.people)
  const [conv, setConv] = createSignal<string | null>(matchMedia('(min-width: 960px)').matches ? '' : null) // null = só a lista (celular)
  const [started, setStarted] = createSignal<string[]>([])
  const [picker, setPicker] = createSignal(false)
  const [tab, setTab] = createSignal<'convs' | 'online'>('convs')
  const my = () => me()?.name ?? ''
  const person = (name: string): Person => ppl.data()?.find((x) => x.name === name)
    ?? (() => { const o = onlineUsers().find((u) => u.name === name); return { name, display: o?.display, picture: o?.picture } })()
  const label = (id: string) => (id ? shown(person(id)) : 'Global')
  const list = createMemo(() => conversations(messages(), my(), unreadBy(), started()))
  const isOnline = (name: string) => onlineUsers().some((u) => u.name === name)

  const open = (id: string) => {
    if (id && !started().includes(id)) setStarted([...started(), id])
    setConv(id)
    setTab('convs')
  }
  // página aberta: a conversa ativa não conta como não lida
  createEffect(conv, (c) => { setOpenConv(c ?? null) })
  onCleanup(() => setOpenConv(null))

  const shownMsgs = createMemo(() => {
    const c = conv() ?? ''
    return messages().filter((m) => (m.kind === 'error' ? (m.to ?? '') === c : convOf(m, my()) === c))
  })
  let log: HTMLDivElement | undefined, box!: HTMLInputElement
  createEffect(shownMsgs, () => { if (log) log.scrollTop = log.scrollHeight })
  const submit = (e: Event) => {
    e.preventDefault()
    const v = box.value.trim()
    if (v && send('chat', v, conv() || undefined)) box.value = ''
  }
  const others = () => (ppl.data() ?? []).filter((p) => p.name !== my() && !list().some((c) => c.id === p.name))

  return (
    <div class={`chats ${conv() !== null ? 'has-conv' : ''}`} data-testid="chats">
      <section class="card chat-list">
        <CardHead title="Chats" icon="chat" info="O global vai para todos que estão online. As conversas privadas só os dois participantes leem. O projetor guarda só as últimas mensagens na memória, e elas somem quando ele reinicia." />
        <div class="seg" role="tablist" aria-label="Lista">
          <button role="tab" aria-selected={(tab() === 'convs') ? "true" : "false"} onClick={() => setTab('convs')}>Conversas</button>
          <button role="tab" aria-selected={(tab() === 'online') ? "true" : "false"} onClick={() => setTab('online')}>Online ({onlineUsers().length})</button>
        </div>
        <Show when={tab() === 'convs'} fallback={<Show when={liveOn()} fallback={<p class="hint">Conectando…</p>}><OnlineList onPick={open} /></Show>}>
          <ul class="conv-list" aria-label="Conversas">
            <For each={list()}>{(c) => (
              <li>
                <button class="conv" aria-current={conv() === c.id ? 'true' : undefined} data-testid={`conv-${c.id || 'global'}`} onClick={() => open(c.id)}>
                  <Show when={c.id} fallback={<span class="avatar teal"><Icon name="chat" /></span>}>
                    <Avatar name={label(c.id)} picture={person(c.id).picture} />
                  </Show>
                  <span class="conv-txt">
                    <b>{label(c.id)}<Show when={c.id && isOnline(c.id)}><span class="dot-on" aria-label="online" /></Show></b>
                    <span class="hint">{c.last ? `${c.last.from === my() ? 'você' : shown(person(c.last.from))}: ${c.last.text}` : c.id ? 'Sem mensagens ainda' : 'Todos que estão online'}</span>
                  </span>
                  <Show when={c.unread}><span class="badge" data-testid={`unread-${c.id || 'global'}`}>{c.unread}</span></Show>
                </button>
              </li>
            )}</For>
          </ul>
          <Show when={ppl.data()} fallback={<div class="skeleton"><span class="sk sk-line" /></div>}>
            <Show when={others().length}>
              <label class="field">
                Nova conversa privada
                <select aria-label="Nova conversa privada" data-testid="new-dm" value="" onChange={(e) => { const v = e.currentTarget.value; e.currentTarget.value = ''; if (v) open(v) }}>
                  <option value="">Escolha uma pessoa…</option>
                  <For each={others()}>{(p) => <option value={p.name}>{shown(p)}</option>}</For>
                </select>
              </label>
            </Show>
          </Show>
        </Show>
      </section>

      <section class="card chat-conv" aria-label={`Conversa: ${label(conv() ?? '')}`}>
        <div class="card-head">
          <h2 class="with-icon" style={{ 'justify-content': 'flex-start' }}>
            <button class="icon-btn small mobile-only" data-tip="Voltar à lista" aria-label="Voltar à lista" onClick={() => setConv(null)}><Icon name="arrowLeft" /></button>
            {label(conv() ?? '')}<Show when={conv()}><span class="hint">· privado</span></Show>
          </h2>
        </div>
        <div class="chat-log" ref={log} role="log" aria-label="Mensagens" data-testid="chat-log">
          <For each={shownMsgs()} fallback={<p class="hint">{conv() ? 'Só vocês dois veem esta conversa.' : 'As mensagens vão para quem está online. O projetor guarda só as últimas, na memória.'}</p>}>{(m) => (
            <Show when={m.kind !== 'error'} fallback={<p class="error">{m.text}</p>}>
              <div class={`msg ${m.from === my() ? 'mine' : ''} ${m.kind}`}>
                <span class="hint">{m.from === my() ? 'você' : shown(person(m.from))} · {clock(new Date(m.at))}</span>
                <ChatBubble m={m} />
              </div>
            </Show>
          )}</For>
        </div>
        <div class="chat-react" role="group" aria-label="Reações rápidas">
          <For each={reactions}>{(r) => <button aria-label={r.label} data-tip={r.label} onClick={() => send('reaction', r.text, conv() || undefined)}>{r.text}</button>}</For>
          <button aria-label="Mais reações: emojis, memes, GIFs e sons" data-tip="Mais reações" data-testid="react-open" onClick={() => setPicker(true)}><Icon name="mood" /></button>
        </div>
        <Show when={picker()}>
          <Chunk fallback={<div class="sheet skeleton" aria-busy="true" />}><ChatReactPicker to={conv() || undefined} onClose={() => setPicker(false)} /></Chunk>
        </Show>
        <form onSubmit={submit} style={{ display: 'flex', gap: '8px' }}>
          <input ref={box} placeholder={conv() ? `Mensagem para ${label(conv()!)}` : 'Mensagem para todos'} aria-label="Mensagem" maxlength={500} autocomplete="off" enterkeyhint="send" style={{ flex: 1, 'min-width': 0 }} />
          <button type="submit" class="primary with-icon" style={{ padding: '0 16px' }}><Icon name="send" /> Enviar</button>
        </form>
      </section>
    </div>
  )
}
