import { gamesApi } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { ReactionSheet } from '../ReactionSheet'

/** Reações da sala (#68): a gaveta compartilhada, mandando para o telão da sala. */
export function ReactPicker(p: { link: RoomLink; onClose: () => void }) {
  const code = p.link.state()!.code
  return (
    <ReactionSheet title="Reagir no telão" room={code} onClose={p.onClose}
      searchSounds={(q) => gamesApi.sounds(code, q).then((r) => r.sounds)}
      onPick={(it) => p.link.send({ type: 'react', kind: it.kind, url: it.url, label: it.label })} />
  )
}
