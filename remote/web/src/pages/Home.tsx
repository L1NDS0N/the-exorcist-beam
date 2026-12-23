import { NowMini } from '../components/NowPlaying'
import { Scenes } from '../components/Scenes'
import { Tiles } from '../components/Tiles'
import { AppsRow, DPad, IrPowerButton, KeyHints, MainKeys, MoreKeys, type Handlers } from '../components/Remote'

/** Início: o controle é o centro da tela; prévia, apps e estatísticas ficam em volta (ou abaixo, no celular). */
export function Home(p: { on: Handlers; onMirror: () => void }) {
  return (
    <div class="home">
      <div class="home-now"><NowMini onOpen={p.onMirror} interval /></div>
      <section class="home-remote glass" aria-label="Controle remoto">
        <DPad />
        <MainKeys />
        <IrPowerButton />
      </section>
      <div class="home-apps"><AppsRow grid /></div>
      <div class="home-more"><Scenes /><MoreKeys on={p.on} /><KeyHints /></div>
      <div class="home-stats"><Tiles /></div>
    </div>
  )
}
