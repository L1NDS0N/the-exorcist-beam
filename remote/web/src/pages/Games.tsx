import { For, Show, createSignal, onSettled } from 'solid-js'
import { CardHead } from '../components/CardHead'
import { cleanCode, gamesApi, type GameDef, type Rank, type RoomInfo } from '../lib/games'
import { notify } from '../lib/store'
import { AsyncButton } from '../components/AsyncButton'
import { Icon } from '../components/Icon'
import { Skeleton } from '../components/Skeleton'
import { ShareButtons } from '../components/ShareButtons'
import { GameGrid } from '../components/games/GameGrid'
import { Ranking } from '../components/games/Parts'

const enter = (code: string, game = '') => { location.href = `/sala/${code}${game && `?jogo=${game}`}` }

/** Aba Jogos: abrir ou entrar em uma sala, e o ranking da família. */
export function Games() {
  const [data, setData] = createSignal<{ rooms: RoomInfo[]; ranking: Rank[]; games?: GameDef[] } | null>(null)
  onSettled(() => { gamesApi.list().then(setData).catch(() => { notify('Não deu para abrir os jogos'); setData({ rooms: [], ranking: [] }) }) })
  const create = async (game?: string) => {
    try { enter((await gamesApi.create()).code, game) } catch (e) { notify((e as Error).message.trim()) }
  }
  let box!: HTMLInputElement
  return (
    <>
      <section class="card">
        <CardHead title='Jogar em família' icon="dice" info='O projetor é o tabuleiro e cada celular é um controle. Quem não tem conta entra só com um apelido.' />
        <AsyncButton class="primary" run={() => create()}>Abrir uma sala</AsyncButton>
        <form class="link-row" onSubmit={(e) => { e.preventDefault(); if (box.value.length === 4) enter(box.value) }}>
          <input ref={box} placeholder="Código da sala" aria-label="Código da sala" autocomplete="off" autocapitalize="characters"
            onInput={(e) => { e.currentTarget.value = cleanCode(e.currentTarget.value) }} />
          <button type="submit">Entrar</button>
        </form>
      </section>
      <Show when={data()?.rooms.length}>
        <section class="card">
          <h2>Salas abertas</h2>
          <For each={data()!.rooms}>{(r) => (
            <div class="room-row">
              <button class="opt" data-testid="room-item" onClick={() => enter(r.code)}>
                <b>{r.code}</b>
                <span class="hint" style={{ 'margin-left': 'auto' }}>{r.game ?? `sala de ${r.host}`} · {r.players === 1 ? '1 pessoa' : `${r.players} pessoas`}</span>
              </button>
              <ShareButtons compact url={`${location.origin}/sala/${r.code}`} title={`Sala ${r.code}`} text={`Entre na sala ${r.code} para jogar comigo:`} />
            </div>
          )}</For>
        </section>
      </Show>
      <section class="card g-card">
        <CardHead title="Escolher um jogo" info="Toque num jogo para abrir a sala já com ele: você vê as regras, chama as pessoas e começa." />
        <Show when={data()} fallback={<Skeleton n={3} />}><GameGrid games={data()!.games ?? []} onOpen={(id) => create(id)} /></Show>
      </section>
      <section class="card">
        <h2><Icon name="trophy" /> Ranking geral</h2>
        <Show when={data()} fallback={<Skeleton n={3} />}><Ranking list={data()!.ranking} games={data()!.games ?? []} /></Show>
      </section>
    </>
  )
}
