import { gamesApi } from '../../lib/games'
import { stopPreview } from '../../lib/reactions'
import type { RoomLink } from '../../lib/room'
import { MediaPicker } from '../MediaPicker'
import { Sheet } from '../Sheet'

/** Gaveta de reações (#68): usa o seletor de mídia compartilhado, com favoritos e recentes. */
export function ReactPicker(p: { link: RoomLink; onClose: () => void }) {
  const code = p.link.state()!.code
  const close = () => { stopPreview(); p.onClose() }
  return (
    <Sheet title="Reagir no telão" onClose={close}>
      <div data-testid="react-picker">
        <MediaPicker searchSounds={(q) => gamesApi.sounds(code, q).then((r) => r.sounds)}
          onPick={(it) => { p.link.send({ type: 'react', kind: it.kind, url: it.url, label: it.label }); close() }} />
      </div>
    </Sheet>
  )
}
