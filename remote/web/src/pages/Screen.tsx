import { Match, Switch, createSignal } from 'solid-js'
import { Mirror } from './Mirror'
import { Media } from './Media'

/** Tela: espelho ao vivo do projetor ou enviar midia para ele. */
export function Screen() {
  const [tab, setTab] = createSignal(localStorage.getItem('hy300.screenTab') === 'media' ? 'media' : 'mirror')
  const go = (t: string) => { setTab(t); localStorage.setItem('hy300.screenTab', t) }
  return (
    <>
      <div class="seg" role="group" aria-label="Seção da tela">
        <button data-tip="Ver e controlar a tela ao vivo" aria-pressed={String(tab() === 'mirror') as 'true' | 'false'} onClick={() => go('mirror')}>Ao vivo</button>
        <button data-tip="Mandar fotos, vídeos e músicas" aria-pressed={String(tab() === 'media') as 'true' | 'false'} onClick={() => go('media')}>Enviar mídia</button>
      </div>
      <Switch>
        <Match when={tab() === 'mirror'}><Mirror /></Match>
        <Match when={tab() === 'media'}><Media /></Match>
      </Switch>
    </>
  )
}
