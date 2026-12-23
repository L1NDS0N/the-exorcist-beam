import { api } from '../lib/api'
import { sendMedia } from '../lib/live'
import { ReactionSheet } from './ReactionSheet'

/** Reações do chat global ou privado: a mesma gaveta das salas de jogo. */
export function ChatReactPicker(p: { to?: string; onClose: () => void }) {
  return (
    <ReactionSheet title={p.to ? 'Reagir na conversa' : 'Reagir no chat global'} onClose={p.onClose}
      searchSounds={(q) => api.soundSearch(q).then((r) => r.sounds)}
      onPick={(it) => sendMedia(it, p.to)} />
  )
}
