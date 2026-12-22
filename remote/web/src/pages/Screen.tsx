import { Match, Switch, lazy } from 'solid-js'
import { Chunk } from '../components/Lazy'
import { screenTab as tab, setScreenTab as go } from '../lib/screen'

const Mirror = lazy(() => import('./Mirror'), { export: 'Mirror' })
const Media = lazy(() => import('./Media'), { export: 'Media' })
const ScreenMessage = lazy(() => import('./ScreenMessage'), { export: 'ScreenMessage' })

/** Tela: espelho ao vivo do projetor, enviar midia ou mandar uma mensagem (popup, #57). */
export function Screen() {
  const seg = (t: 'mirror' | 'media' | 'msg', label: string) => (
    <button aria-pressed={String(tab() === t) as 'true' | 'false'} onClick={() => go(t)}>{label}</button>
  )
  return (
    <>
      <div class="seg" role="group" aria-label="Seção da tela">
        {seg('mirror', 'Ao vivo')}{seg('media', 'Enviar mídia')}{seg('msg', 'Mensagem')}
      </div>
      <Chunk on={tab()}><Switch>
        <Match when={tab() === 'mirror'}><Mirror /></Match>
        <Match when={tab() === 'media'}><Media /></Match>
        <Match when={tab() === 'msg'}><ScreenMessage /></Match>
      </Switch></Chunk>
    </>
  )
}
