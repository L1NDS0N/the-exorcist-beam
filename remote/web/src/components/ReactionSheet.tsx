import { stopPreview } from '../lib/reactions'
import type { MediaItem } from '../lib/favorites'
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
  onClose: () => void
}) {
  const close = () => { stopPreview(); p.onClose() }
  return (
    <Sheet title={p.title} onClose={close}>
      <div data-testid="react-picker">
        <MediaPicker searchSounds={p.searchSounds} onPick={(it) => { p.onPick(it); close() }} />
      </div>
    </Sheet>
  )
}
