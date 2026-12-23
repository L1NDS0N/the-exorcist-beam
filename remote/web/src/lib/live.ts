import { createSignal } from 'solid-js'
import { me, refreshMe } from './auth'
import { append, convOf, mergeHistory, preview, totalUnread, type Msg, type Online, type WsEvent } from './chat'
import { openSocket, type Socket } from './socket'
import { notify } from './store'

/** Quem está com o painel aberto agora. */
export const [onlineUsers, setOnlineUsers] = createSignal<Online[]>([])
/** Mensagens desta aba + o histórico curto que o projetor manda ao conectar. */
export const [messages, setMessages] = createSignal<Msg[]>([])
/** Não lidas por conversa ("" = global; senão, nome da pessoa). */
export const [unreadBy, setUnreadBy] = createSignal<Record<string, number>>({})
export const unread = () => totalUnread(unreadBy())
export const [liveOn, setLiveOn] = createSignal(false)

let socket: Socket | null = null
/** Conversa aberta na página de Chats (null = página fechada). */
let openConv: string | null = null
let gotHistory = false

/** Abrir uma conversa zera as não lidas dela. */
export function setOpenConv(c: string | null) {
  openConv = c
  if (c !== null) markRead(c)
}

export function markRead(c: string) {
  setUnreadBy((u) => (u[c] ? { ...u, [c]: 0 } : u))
}

function receive(e: WsEvent) {
  if (e.type === 'presence') { setOnlineUsers(e.users ?? []); return }
  if (e.type === 'history') {
    setMessages((l) => mergeHistory(l, e.msgs))
    gotHistory = true
    return
  }
  setMessages((l) => append(l, e))
  const my = me()?.name ?? ''
  if (e.type === 'error' || e.from === my) return
  const c = convOf({ from: e.from ?? '', to: e.to }, my)
  if (openConv === c) return
  setUnreadBy((u) => ({ ...u, [c]: (u[c] ?? 0) + 1 }))
  if (gotHistory) notify(c ? `${e.from} (privado): ${preview(e)}` : `${e.from}: ${preview(e)}`)
}

/** Envia ao global (sem `to`) ou só para uma pessoa. */
export function send(type: 'chat' | 'reaction', text: string, to?: string): boolean {
  if (socket?.send(to ? { type, text, to } : { type, text })) return true
  notify('Sem conexão com o chat')
  return false
}

/** Reação com mídia (emoji Noto, meme, GIF ou som) do seletor compartilhado. */
export function sendMedia(it: { kind: 'img' | 'sound'; url: string; label: string }, to?: string): boolean {
  const m = { type: 'reaction', kind: it.kind, url: it.url, label: it.label }
  if (socket?.send(to ? { ...m, to } : m)) return true
  notify('Sem conexão com o chat')
  return false
}

/** Conecta enquanto o painel estiver aberto. Devolve a função que desliga. */
export function startLive(): () => void {
  const s = openSocket('/api/ws', {
    open: () => setLiveOn(true),
    message: (m) => receive(m as WsEvent),
    down: () => {
      setLiveOn(false)
      setOnlineUsers([])
      refreshMe().catch(() => {}) // sessão encerrada volta para o login
    },
  })
  socket = s
  return () => {
    s.stop()
    socket = null
    gotHistory = false
    setLiveOn(false)
    setOnlineUsers([])
    setMessages([])
    setUnreadBy({})
  }
}
