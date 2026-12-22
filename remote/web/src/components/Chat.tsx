import { For, Show, createEffect, onCleanup, onSettled } from 'solid-js'
import { me } from '../lib/auth'
import { activeFor, people, reactions, summary } from '../lib/chat'
import { clock } from '../lib/format'
import { liveOn, messages, onlineUsers, send, setChatOpen, unread } from '../lib/live'
import { clockSkew, now } from '../lib/store'
import { Avatar } from './Avatar'
import { Icon } from './Icon'
import { Sheet } from './Sheet'

/** Topo do painel: avatares de quem está online; toque abre o chat. */
export function OnlineButton(p: { onClick: () => void }) {
  const list = () => people(onlineUsers())
  return (
    <button data-tip="Ver quem está online e abrir o chat" class="online" data-testid="online" onClick={() => p.onClick()}
      aria-label={`${summary(onlineUsers())}. Abrir chat${unread() ? `, ${unread()} não lidas` : ''}`}>
      <span class="avatars"><For each={list().slice(0, 3)}>{(u) => <Avatar name={u.name} picture={u.picture} />}</For></span>
      <Show when={list().length > 3}><span class="muted">+{list().length - 3}</span></Show>
      <Icon name="chat" />
      <Show when={unread()}><span class="unread" data-testid="unread">{unread()}</span></Show>
    </button>
  )
}

/** Lista de quem está online, com aparelho e tempo. */
export function OnlineList() {
  return (
    <ul class="online-list" data-testid="online-list" aria-label="Quem está online">
      <For each={onlineUsers()}>{(u) => (
        <li>
          <Avatar name={u.name} picture={u.picture} />
          <span>{u.name}{u.name === me()?.name ? ' (você)' : ''}</span>
          <span class="hint">{u.device === 'pc' ? 'PC' : 'celular'} · {activeFor(u.since, now() + clockSkew())}</span>
        </li>
      )}</For>
    </ul>
  )
}

export function ChatSheet(p: { onClose: () => void }) {
  let log!: HTMLDivElement, box!: HTMLInputElement
  onSettled(() => { setChatOpen(true) })
  onCleanup(() => setChatOpen(false))
  createEffect(messages, () => { log.scrollTop = log.scrollHeight })
  const submit = (e: Event) => {
    e.preventDefault()
    const v = box.value.trim()
    if (v && send('chat', v)) box.value = ''
  }
  return (
    <Sheet title="Quem está online" onClose={p.onClose}>
      <Show when={liveOn()} fallback={<p class="hint" style={{ margin: 0 }}>Conectando…</p>}><OnlineList /></Show>
      <div class="chat-log" ref={log} role="log" aria-label="Mensagens" data-testid="chat-log">
        <For each={messages()} fallback={<p class="hint">As mensagens vão só para quem está online e não ficam guardadas.</p>}>{(m) => (
          <Show when={m.kind !== 'error'} fallback={<p class="error">{m.text}</p>}>
            <div class={`msg ${m.from === me()?.name ? 'mine' : ''} ${m.kind}`}>
              <span class="hint">{m.from === me()?.name ? 'você' : m.from} · {clock(new Date(m.at))}</span>
              <span class="txt">{m.text}</span>
            </div>
          </Show>
        )}</For>
      </div>
      <div class="chat-react" role="group" aria-label="Reações rápidas">
        <For each={reactions}>{(r) => <button aria-label={r.label} data-tip={r.label} onClick={() => send('reaction', r.text)}>{r.text}</button>}</For>
      </div>
      <form onSubmit={submit} style={{ display: 'flex', gap: '8px' }}>
        <input ref={box} placeholder="Mensagem" aria-label="Mensagem" maxlength={500} autocomplete="off" enterkeyhint="send" style={{ flex: 1, 'min-width': 0 }}
          onKeyDown={(e) => { if (e.key === 'Escape') p.onClose() }} />
        <button data-tip="Enviar" type="submit" class="primary" style={{ padding: '0 16px' }}>Enviar</button>
      </form>
    </Sheet>
  )
}
