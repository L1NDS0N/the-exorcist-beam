import { For, Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { gameUIs } from '../games'
import { Chunk } from '../components/Lazy'
import { cleanCode, gamesApi, names } from '../lib/games'
import { useRoom, type RoomLink } from '../lib/room'
import { Logo } from '../components/Logo'
import { Avatar } from '../components/Avatar'
import { Ranking, RoomQR, Scoreboard, Timer } from '../components/games/Parts'

/**
 * /tv: o telão. Com ?sala=CODIGO abre direto (sem login); sem código, acha a sala
 * mais nova se este navegador estiver logado.
 */
export function Tv() {
  const [code, setCode] = createSignal(cleanCode(new URLSearchParams(location.search).get('sala') ?? ''))
  document.title = 'Telão · The Exorcist Beam'
  return (
    <div class="tv">
      <Show when={code().length === 4} fallback={<Waiting found={setCode} />}>
        <Screen code={code()} done={() => setCode('')} />
      </Show>
    </div>
  )
}

/** Sem sala: procura uma a cada 3 s, só enquanto esta tela está aberta. */
function Waiting(p: { found: (code: string) => void }) {
  const [asks, setAsks] = createSignal(false)
  let timer: number | undefined
  let gone = false
  const look = async () => {
    try {
      const r = await gamesApi.list()
      if (gone) return
      if (r.rooms.length) return p.found(r.rooms[0].code)
      setAsks(false)
    } catch { setAsks(true) } // sem login: só com o código
    if (!gone) timer = window.setTimeout(look, 3000)
  }
  look()
  onCleanup(() => { gone = true; clearTimeout(timer) })
  return (
    <div class="tv-center">
      <Logo size={160} animated />
      <h1>Jogos em família</h1>
      <Show when={asks()} fallback={<p>Abra uma sala em <b>Jogos</b>, no painel do celular.</p>}>
        <p>Digite o código da sala</p>
        <input class="code" aria-label="Código da sala" placeholder="ABCD" autocomplete="off" autofocus
          onInput={(e) => { const v = cleanCode(e.currentTarget.value); e.currentTarget.value = v; if (v.length === 4) p.found(v) }} />
      </Show>
    </div>
  )
}

function Screen(p: { code: string; done: () => void }) {
  const link = useRoom(p.code, true)
  const s = () => link.state()
  return (
    <Show when={!link.closed()} fallback={<Closed text={link.closed()} done={p.done} />}>
      <Show when={s()} fallback={<div class="tv-center"><Logo size={160} animated /><p>Conectando à sala {p.code}…</p></div>}>
        <Switch>
          <Match when={s()!.phase === 'lobby'}><TvLobby link={link} /></Match>
          <Match when={s()!.phase === 'playing'}>
            <div class="tv-game">
              <header><b>{s()!.game?.name}</b><Timer deadline={s()!.deadline} skew={link.skew()} /><span>Sala {p.code}</span></header>
              <main><Chunk><Show when={gameUIs[s()!.game?.id ?? '']} keyed>{(u) => <u.Tv room={s()!} link={link} />}</Show></Chunk></main>
              <aside><Scoreboard players={s()!.players} /></aside>
            </div>
          </Match>
          <Match when={s()!.phase === 'over'}><TvOver link={link} /></Match>
        </Switch>
      </Show>
    </Show>
  )
}

function Closed(p: { text: string; done: () => void }) {
  const t = setTimeout(() => p.done(), 4000)
  onCleanup(() => clearTimeout(t))
  return <div class="tv-center"><Logo size={160} /><h1>{p.text}</h1></div>
}

function TvLobby(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  return (
    <div class="tv-lobby">
      <section class="tv-join">
        <p>Aponte a câmera para entrar</p>
        <RoomQR code={s().code} />
        <strong data-testid="tv-code">{s().code}</strong>
      </section>
      <section>
        <h1>Quem vai jogar?</h1>
        <ul class="tv-players" data-testid="tv-players">
          <For each={s().players}>{(x) => <li class={x.online ? '' : 'away'}><Avatar name={x.name} /> {x.name}</li>}</For>
        </ul>
        <Show when={s().ranking?.length}><h2>Ranking da família</h2><Ranking list={s().ranking!.slice(0, 5)} /></Show>
      </section>
    </div>
  )
}

function TvOver(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const won = () => s().players.filter((x) => s().winners?.includes(x.id)).map((x) => x.name)
  return (
    <div class="tv-lobby">
      <section class="tv-center">
        <span class="tv-cup" aria-hidden="true">🏆</span>
        <h1 data-testid="tv-winner">{won().length ? names(won()) : 'Ninguém pontuou'}</h1>
        <p>{s().game?.name}</p>
      </section>
      <section><h2>Placar</h2><Scoreboard players={s().players} /></section>
    </div>
  )
}
