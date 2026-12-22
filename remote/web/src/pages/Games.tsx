import { For, Show, createSignal, onSettled } from 'solid-js'
import { CardHead } from '../components/CardHead'
import { cleanCode, gamesApi, type Rank, type RoomInfo } from '../lib/games'
import { notify } from '../lib/store'
import { Icon } from '../components/Icon'
import { ShareButtons } from '../components/ShareButtons'
import { Ranking } from '../components/games/Parts'

const enter = (code: string) => { location.href = `/sala/${code}` }

/** Aba Jogos: abrir ou entrar em uma sala, e o ranking da família. */
export function Games() {
  const [data, setData] = createSignal<{ rooms: RoomInfo[]; ranking: Rank[] } | null>(null)
  const [busy, setBusy] = createSignal(false)
  onSettled(() => { gamesApi.list().then(setData).catch(() => notify('Não deu para abrir os jogos')) })
  const create = async () => {
    setBusy(true)
    try { enter((await gamesApi.create()).code) } catch (e) { notify((e as Error).message.trim()); setBusy(false) }
  }
  let box!: HTMLInputElement
  return (
    <>
      <section class="card">
        <CardHead title='Jogar em família' icon="dice" info='O projetor é o tabuleiro e cada celular é um controle. Quem não tem conta entra só com um apelido.' />
        <button data-tip="Criar uma sala de jogos nova" class="primary" disabled={busy()} onClick={create}>Abrir uma sala</button>
        <form style={{ display: 'flex', gap: '8px' }} onSubmit={(e) => { e.preventDefault(); if (box.value.length === 4) enter(box.value) }}>
          <input ref={box} placeholder="Código da sala" aria-label="Código da sala" autocomplete="off" autocapitalize="characters" style={{ flex: 1, 'min-width': 0 }}
            onInput={(e) => { e.currentTarget.value = cleanCode(e.currentTarget.value) }} />
          <button data-tip="Entrar" type="submit" style={{ padding: '0 16px' }}>Entrar</button>
        </form>
      </section>
      <Show when={data()?.rooms.length}>
        <section class="card">
          <h2>Salas abertas</h2>
          <For each={data()!.rooms}>{(r) => (
            <div class="room-row">
              <button class="opt" data-tip={`Entrar na sala ${r.code}`} data-testid="room-item" onClick={() => enter(r.code)}>
                <b>{r.code}</b>
                <span class="hint" style={{ 'margin-left': 'auto' }}>{r.game ?? `sala de ${r.host}`} · {r.players === 1 ? '1 pessoa' : `${r.players} pessoas`}</span>
              </button>
              <ShareButtons compact url={`${location.origin}/sala/${r.code}`} title={`Sala ${r.code}`} text={`Entre na sala ${r.code} para jogar comigo:`} />
            </div>
          )}</For>
        </section>
      </Show>
      <section class="card">
        <h2><Icon name="trophy" /> Ranking da família</h2>
        <Ranking list={data()?.ranking ?? []} />
      </section>
    </>
  )
}
