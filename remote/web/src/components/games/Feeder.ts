import { onCleanup } from 'solid-js'
import type { RoomState } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { markSeen, type Feed } from '../../lib/quizdata'

/**
 * Alimenta o projetor com a próxima pergunta enquanto a fase for "load". O anfitrião
 * manda na hora; os outros celulares só depois de 3 s (se o dele estiver dormindo).
 * Se o projetor ignorar (repetida na sala), manda outra a cada 2,5 s.
 */
export function useFeeder(p: { room: RoomState; link: RoomLink }, need: () => number | null, make: (n: number, skip: Set<string>) => Promise<Feed | undefined>) {
  let n = 0, since = 0, last = 0, busy = false
  const skip = new Set<string>()
  const tick = async () => {
    const want = need()
    if (want === null || busy) return
    const now = Date.now()
    if (want !== n) { n = want; since = now; last = 0 }
    const wait = p.room.control ? 0 : 3000
    if (now - since < wait || (last && now - last < 2500)) return
    busy = true
    try {
      const f = await make(n, skip)
      if (f && need() === n) {
        skip.add(f.id)
        markSeen(f.id)
        p.link.act('feed', f)
        last = Date.now()
      }
    } catch { last = Date.now() /* sem rede: tenta de novo */ } finally { busy = false }
  }
  const t = setInterval(tick, 400)
  onCleanup(() => clearInterval(t))
}
