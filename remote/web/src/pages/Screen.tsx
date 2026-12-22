import { Match, Switch, lazy } from 'solid-js'
import { Chunk } from '../components/Lazy'
import { screenTab as tab, setScreenTab as go } from '../lib/screen'

const Mirror = lazy(() => import('./Mirror'), { export: 'Mirror' })
const Media = lazy(() => import('./Media'), { export: 'Media' })

/** Tela: espelho ao vivo do projetor ou enviar midia para ele. */
export function Screen() {
  return (
    <>
      <div class="seg" role="group" aria-label="Seção da tela">
        <button data-tip="Ver e controlar a tela ao vivo" aria-pressed={String(tab() === 'mirror') as 'true' | 'false'} onClick={() => go('mirror')}>Ao vivo</button>
        <button data-tip="Mandar fotos, vídeos e músicas" aria-pressed={String(tab() === 'media') as 'true' | 'false'} onClick={() => go('media')}>Enviar mídia</button>
      </div>
      <Chunk on={tab()}><Switch>
        <Match when={tab() === 'mirror'}><Mirror /></Match>
        <Match when={tab() === 'media'}><Media /></Match>
      </Switch></Chunk>
    </>
  )
}
