import { NowPlaying } from '../components/NowPlaying'
import { Tiles } from '../components/Tiles'
import { DPad, QuickKeys } from '../components/Remote'

export function Home(p: { onKeyboard: () => void; onSchedule: () => void }) {
  return (
    <>
      <NowPlaying />
      <div class="mobile-only" style={{ display: 'flex', 'flex-direction': 'column', gap: '14px' }}>
        <Tiles />
        <DPad />
        <QuickKeys onKeyboard={p.onKeyboard} onSchedule={p.onSchedule} />
      </div>
    </>
  )
}
