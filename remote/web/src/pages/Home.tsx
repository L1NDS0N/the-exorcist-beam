import { NowPlaying } from '../components/NowPlaying'
import { Tiles } from '../components/Tiles'
import { RemoteBlock, type Handlers } from '../components/Remote'

export function Home(p: { on: Handlers }) {
  return (
    <>
      <NowPlaying />
      <div class="mobile-only" style={{ display: 'flex', 'flex-direction': 'column', gap: '14px' }}>
        <Tiles />
        <RemoteBlock on={p.on} />
      </div>
    </>
  )
}
