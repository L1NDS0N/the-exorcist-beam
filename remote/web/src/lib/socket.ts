import { backoff } from './chat'

type Handlers = {
  message: (data: unknown) => void
  open?: () => void
  /** Caiu (vai tentar de novo). Devolver false desiste. */
  down?: () => void | boolean | Promise<boolean>
}

/** WebSocket que reconecta sozinho até stop(). `path` como função é relido a cada conexão. */
export function openSocket(path: string | (() => string), on: Handlers) {
  let ws: WebSocket
  let stopped = false
  let tries = 0
  let timer: number | undefined
  const connect = () => {
    ws = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}${typeof path === 'string' ? path : path()}`)
    ws.onopen = () => { tries = 0; on.open?.() }
    ws.onmessage = (m) => { if (!stopped) on.message(JSON.parse(m.data as string)) }
    ws.onclose = async () => {
      if (stopped) return
      if ((await on.down?.()) === false || stopped) return
      timer = window.setTimeout(connect, backoff(tries++))
    }
  }
  connect()
  return {
    /** false = sem conexão agora. */
    send(v: unknown): boolean {
      if (ws.readyState !== WebSocket.OPEN) return false
      ws.send(JSON.stringify(v))
      return true
    },
    stop() { stopped = true; clearTimeout(timer); ws.close() },
  }
}
export type Socket = ReturnType<typeof openSocket>
