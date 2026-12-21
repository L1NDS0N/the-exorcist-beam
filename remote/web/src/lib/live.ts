import { createSignal } from 'solid-js'
import { me, refreshMe } from './auth'
import { append, backoff, type Msg, type Online, type WsEvent } from './chat'
import { notify } from './store'

/** Quem está com o painel aberto agora. */
export const [onlineUsers, setOnlineUsers] = createSignal<Online[]>([])
/** Mensagens desde que esta aba abriu (o projetor não guarda nenhuma). */
export const [messages, setMessages] = createSignal<Msg[]>([])
export const [unread, setUnread] = createSignal(0)
export const [liveOn, setLiveOn] = createSignal(false)

let ws: WebSocket | null = null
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
  if (ws?.readyState !== WebSocket.OPEN) { notify('Sem conexão com o chat'); return false }
  ws.send(JSON.stringify({ type, text }))
  return true
}

/** Conecta enquanto o painel estiver aberto. Devolve a função que desliga. */
export function startLive(): () => void {
  let stopped = false
  let tries = 0
  let timer: number | undefined
  const connect = () => {
    const s = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/ws`)
    ws = s
    s.onopen = () => { tries = 0; setLiveOn(true) }
    s.onmessage = (m) => receive(JSON.parse(m.data as string) as WsEvent)
    s.onclose = () => {
      if (stopped) return
      setLiveOn(false)
      setOnlineUsers([])
      refreshMe().catch(() => {}) // sessão encerrada volta para o login
      timer = window.setTimeout(connect, backoff(tries++))
    }
  }
  connect()
  return () => {
    stopped = true
    clearTimeout(timer)
    ws?.close()
    ws = null
    setLiveOn(false)
    setOnlineUsers([])
    setMessages([])
    setUnread(0)
  }
}
