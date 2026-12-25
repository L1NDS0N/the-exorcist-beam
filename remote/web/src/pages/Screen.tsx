import { Match, Show, Switch, lazy } from 'solid-js'
import { Chunk } from '../components/Lazy'
import { screenTab, setScreenTab as go, type ScreenTab } from '../lib/screen'
import { Tabs, type TabItem } from '../components/Tabs'
import { guest } from '../lib/auth'

const Mirror = lazy(() => import('./Mirror'), { export: 'Mirror' })
const Sources = lazy(() => import('./Sources'), { export: 'Sources' })
const Media = lazy(() => import('./Media'), { export: 'Media' })
const ScreenMessage = lazy(() => import('./ScreenMessage'), { export: 'ScreenMessage' })

/** Tela: ao vivo (espelho do projetor, câmera e tela deste aparelho), enviar midia ou mandar uma mensagem (popup, #57). */
export function Screen() {
  const tab = () => (guest() && screenTab() === 'msg' ? 'mirror' : screenTab())
  const items = (): TabItem<ScreenTab>[] => [['mirror', 'Ao vivo'], ['media', 'Enviar mídia'], ...(guest() ? [] : [['msg', 'Mensagem'] as TabItem<ScreenTab>])]
  return (
    <>
      <Tabs label="Seção da tela" items={items()} value={tab()} onPick={go} />
      <Chunk on={tab()}><Switch>
        <Match when={tab() === 'mirror'}><Mirror /><Show when={!guest()}><Sources /></Show></Match>
        <Match when={tab() === 'media'}><Media /></Match>
        <Match when={tab() === 'msg'}><ScreenMessage /></Match>
      </Switch></Chunk>
    </>
  )
}
