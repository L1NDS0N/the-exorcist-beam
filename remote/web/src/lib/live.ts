import { createSignal } from 'solid-js'
import { me, refreshMe } from './auth'
import { append, type Msg, type Online, type WsEvent } from './chat'
import { openSocket, type Socket } from './socket'
import { notify } from './store'

/** Quem está com o painel aberto agora. */
export const [onlineUsers, setOnlineUsers] = createSignal<Online[]>([])
/** Mensagens desde que esta aba abriu (o projetor não guarda nenhuma). */
export const [messages, setMessages] = createSignal<Msg[]>([])
export const [unread, setUnread] = createSignal(0)
export const [liveOn, setLiveOn] = createSignal(false)

let socket: Socket | null = null
let chatOpen = false

/** Com o chat aberto, nada conta como não lido. */
export function setChatOpen(v: boolean) {
  chatOpen = v
  if (v) setUnread(0)
}

function receive(e: WsEvent) {
  if (e.type === 'presence') { setOnlineUsers(e.users ?? []); return }
  setMessages((l) => append(l, e))
  if (!chatOpen && e.from !== me()?.name) {
    setUnread((n) => n + 1)
    notify(`${e.from}: ${e.text}`)
  }
}

export function send(type: 'chat' | 'reaction', text: string): boolean {
  if (socket?.send({ type, text })) return true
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
    setLiveOn(false)
    setOnlineUsers([])
    setMessages([])
    setUnread(0)
  }
}
