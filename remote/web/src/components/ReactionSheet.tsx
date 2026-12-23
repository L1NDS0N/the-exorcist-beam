import { stopPreview } from '../lib/reactions'
import type { MediaItem } from '../lib/favorites'
import { uploadOwn } from '../lib/ownmedia'
import { notify } from '../lib/store'
import { MediaPicker, type SoundHit } from './MediaPicker'
import { Sheet } from './Sheet'

/**
 * Gaveta de reações única (#111): a mesma do chat da sala, do chat global e de onde mais
 * houver reação. Emojis Noto, memes, GIFs e sons com prévia, favoritos e recentes;
 * quem usa só diz para onde vai (onPick) e onde buscar sons.
 */
export function ReactionSheet(p: {
  title: string
  searchSounds: (q: string) => Promise<SoundHit[]>
  onPick: (it: MediaItem) => void
  /** Sala de jogo: convidado sem conta envia a própria mídia por ela. */
  room?: string
  onClose: () => void
}) {
  const close = () => { stopPreview(); p.onClose() }
  const pick = async (it: MediaItem) => {
    if (it.file) {
      try { it = { kind: it.kind, label: it.label, url: await uploadOwn(it.file, p.room) } }
      catch (e) { notify((e as Error).message); return }
    }
    p.onPick(it)
    close()
  }
  return (
    <Sheet title={p.title} onClose={close}>
      <div data-testid="react-picker">
        <MediaPicker own searchSounds={p.searchSounds} onPick={pick} />
      </div>
    </Sheet>
  )
}
