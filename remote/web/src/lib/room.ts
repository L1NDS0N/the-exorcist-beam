import { createSignal, createStore, onCleanup, reconcile } from 'solid-js'
import { gamesApi, type Reaction, type RoomState } from './games'
import { openSocket } from './socket'
import { notify } from './store'

type Msg = ({ type: 'room' } & RoomState) | { type: 'error'; text: string } | { type: 'closed'; text: string } | ({ type: 'react' } & Reaction) | { type: 'aiError'; text: string }

/** Liga esta tela a uma sala. Precisa ser chamada dentro de um componente. */
export function useRoom(code: string, tv: boolean) {
  // store + reconcile por id: a cada estado novo só muda na tela o que mudou (e as animações continuam)
  const [box, setBox] = createStore<{ room: RoomState | null }>({ room: null })
  const [skew, setSkew] = createSignal(0)
  const [closed, setClosed] = createSignal('')
  const [online, setOnline] = createSignal(false)
  // reações chegam como eventos soltos; quem quiser ouvir se inscreve
  const reactSubs = new Set<(r: Reaction) => void>()
  const aiErrSubs = new Set<(text: string) => void>()
  const socket = openSocket(gamesApi.socket(code, tv), {
    open: () => setOnline(true),
    message: (raw) => {
      const m = raw as Msg
      if (m.type === 'closed') { setClosed(m.text); socket.stop(); return }
      if (m.type === 'error') { notify(m.text); return }
      if (m.type === 'react') { for (const f of reactSubs) f(m); return }
      if (m.type === 'aiError') { for (const f of aiErrSubs) f(m.text); return }
      setSkew(m.now - Date.now())
      setBox(reconcile({ room: m }, 'id'))
    },
    down: async () => {
      setOnline(false)
      try {
        const known = (await gamesApi.info(code)).known
        if (known || tv) return true
        setClosed('Você saiu da sala.')
      } catch (e) {
        if (!(e as Error).message.startsWith('sala')) return true // projetor fora do ar: insiste
        setClosed('A sala foi encerrada.')
      }
      return false
    },
  })
  onCleanup(() => socket.stop())
  const send = (v: object) => { if (!socket.send(v)) notify('Sem conexão com a sala') }
  return {
    state: () => box.room,
    skew, closed, online, send,
    /** Ouve as reações (toasts e sons do telão). Devolve o "parar de ouvir". */
    onReact: (f: (r: Reaction) => void) => { reactSubs.add(f); return () => { reactSubs.delete(f) } },
    /** Jogada recusada da IA (só no anfitrião). */
    onAIError: (f: (text: string) => void) => { aiErrSubs.add(f); return () => { aiErrSubs.delete(f) } },


    /** Jogada: vai para as regras do jogo em andamento. */
    act: (kind: string, data?: unknown) => send({ type: 'act', kind, data }),
  }
}
export type RoomLink = ReturnType<typeof useRoom>
