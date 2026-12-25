import { For, Match, Show, Switch, createEffect, createSignal, onCleanup } from 'solid-js'
import { gameUIs } from '../games'
import { Chunk } from '../components/Lazy'
import { cleanCode, gamesApi, lookOf, names, secondsLeft } from '../lib/games'
import { useRoom, type RoomLink } from '../lib/room'
import { music, reducedMotion, setSound, sfx, soundLocked, soundPrefs, unlockSound } from '../lib/sound'
import { Logo } from '../components/Logo'
import { Icon } from '../components/Icon'
import { Ranking, Timer } from '../components/games/Parts'
import { Face, Tarja, TopBar } from '../components/games/Telao'
import { TvParty, TvPartyLine } from '../components/games/Party'
import { TvChat, TvReactions } from '../components/games/TvSocial'
import { fitStage } from '../lib/fitStage'
import { championText, standings } from '../lib/party'
import '../telao.css'

/**
 * /tv: o telão. Com ?sala=CODIGO abre direto (sem login); sem código, acha a sala
 * mais nova se este navegador estiver logado. Só recebe o estado público da sala.
 */
export function Tv() {
  const [code, setCode] = createSignal(cleanCode(new URLSearchParams(location.search).get('sala') ?? ''))
  document.title = 'Telão · The Exorcist Beam'
  // o navegador só deixa tocar som depois de um toque ou tecla (no projetor: OK do controle)
  const wake = () => unlockSound()
  window.addEventListener('pointerdown', wake)
  window.addEventListener('keydown', wake)
  unlockSound()
  onCleanup(() => { window.removeEventListener('pointerdown', wake); window.removeEventListener('keydown', wake); music(null) })
  return (
    <div class={`tv ${reducedMotion() ? 'calm' : ''}`}>
      <Show when={code().length === 4} fallback={<Waiting found={setCode} />}>
        <Screen code={code()} done={() => setCode('')} />
      </Show>
      <SoundBar />
    </div>
  )
}

/** Som: liga/desliga e volume, no canto do telão. */
function SoundBar() {
  return (
    <div class="tv-sound">
      <Show when={soundLocked() && !soundPrefs().muted}><span class="tv-sound-hint">🔊 aperte OK para ligar o som</span></Show>
      <button data-tip={soundPrefs().muted ? 'Ligar o som' : 'Silenciar'} aria-label={soundPrefs().muted ? 'Ligar o som' : 'Silenciar'} aria-pressed={String(soundPrefs().muted) as 'true' | 'false'}
        onClick={() => { unlockSound(); setSound({ muted: !soundPrefs().muted }) }}><Icon name={soundPrefs().muted ? 'mute' : 'volUp'} /></button>
      <input type="range" min="0" max="1" step="0.1" value={soundPrefs().volume} aria-label="Volume do telão"
        onInput={(e) => setSound({ volume: Number(e.currentTarget.value), muted: false })} />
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
      <h1>🎲 Jogos em família 🎉</h1>
      <Show when={asks()} fallback={<p>Abra uma sala em <b>Jogos</b>, no painel do celular.</p>}>
        <p>Digite o código da sala</p>
        <input class="code" aria-label="Código da sala" placeholder="ABCD" autocomplete="off" autofocus
          onInput={(e) => { const v = cleanCode(e.currentTarget.value); e.currentTarget.value = v; if (v.length === 4) p.found(v) }} />
      </Show>
    </div>
  )
}

/** Trilha e efeitos acompanham o estado da sala (sem nada pesado: só WebAudio). */
function useSoundtrack(link: RoomLink) {
  const s = () => link.state()
  createEffect(() => (s() ? `${s()!.phase}:${s()!.game?.id ?? ''}` : ''), (key, prev) => {
    if (!key) return
    const [phase, game] = key.split(':')
    music(phase === 'playing' ? game : phase === 'lobby' ? 'lobby' : null)
    if (prev === undefined) return
    if (phase === 'playing' && !prev.startsWith('playing')) sfx('start')
    if (phase === 'over') sfx('win')
  })
  createEffect(() => s()?.players.reduce((n, x) => n + x.score, 0) ?? 0, (total, prev) => {
    if (prev !== undefined && total > prev) sfx('point')
  })
  createEffect(() => s()?.players.length ?? 0, (n, prev) => {
    if (prev !== undefined && n > prev) sfx('pop')
  })
  // tique-taque nos últimos 5 s
  const t = setInterval(() => {
    const left = secondsLeft(s()?.deadline, Date.now(), link.skew())
    if (s()?.phase === 'playing' && left > 0 && left <= 5) sfx('tick')
  }, 1000)
  onCleanup(() => clearInterval(t))
}

function Screen(p: { code: string; done: () => void }) {
  const link = useRoom(p.code, true)
  const s = () => link.state()
  useSoundtrack(link)
  const look = () => lookOf(s()?.phase === 'lobby' ? undefined : s()?.game?.id)
  return (
    <Show when={!link.closed()} fallback={<Closed text={link.closed()} done={p.done} />}>
      <Show when={s()} fallback={<div class="tv-center"><Logo size={160} animated /><p>Conectando à sala {p.code}…</p></div>}>
        <div class="tv-stage" style={{ '--accent': look().color, '--ray1': look().rays[0], '--ray2': look().rays[1] }}>
          <TopBar room={s()!} />
          <Switch>
            <Match when={s()!.phase === 'lobby'}><TvLobby link={link} /></Match>
            <Match when={s()!.phase === 'playing'}>
              <div class="tv-game">
                <Floaties emoji={look().emoji} />
                <header>
                  <Tarja text={s()!.game?.name ?? ''} emoji={look().emoji} />
                  <Timer deadline={s()!.deadline} skew={link.skew()} />
                  <Show when={s()!.party}><TvPartyLine room={s()!} /></Show>
                </header>
                <main ref={fitStage}><div class="tv-fit"><Chunk><Show when={gameUIs[s()!.game?.id ?? '']} keyed>{(u) => <u.Tv room={s()!} link={link} />}</Show></Chunk></div></main>
              </div>
            </Match>
            <Match when={s()!.phase === 'over'}><TvOver link={link} /></Match>
          </Switch>
          <TvChat room={s()!} />
          <TvReactions link={link} />

        </div>
      </Show>
    </Show>
  )
}

/** Poucos emojis boiando ao fundo (só CSS; some com movimento reduzido). */
function Floaties(p: { emoji: string }) {
  return (
    <div class="tv-floaties" aria-hidden="true">
      <For each={[0, 1, 2, 3, 4]}>{(i) => <span style={{ '--i': String(i) }}>{i % 2 ? '✨' : p.emoji}</span>}</For>
    </div>
  )
}

function Closed(p: { text: string; done: () => void }) {
  const t = setTimeout(() => p.done(), 4000)
  onCleanup(() => clearTimeout(t))
  return <div class="tv-center"><Logo size={160} /><h1>{p.text}</h1></div>
}

function TvLobby(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  // jogadores em roda, em volta do logo; a última vaga chama mais gente
  const seats = () => s().players.length + 1
  const at = (i: number) => {
    const a = (i / seats()) * 2 * Math.PI - Math.PI / 2
    return { '--x': `${(Math.cos(a) * 42).toFixed(1)}%`, '--y': `${(Math.sin(a) * 40).toFixed(1)}%` }
  }
  return (
    <div class="tv-lobby">
      <Floaties emoji="🎲" />
      <section class="tv-ring">
        <div class="tv-hub"><Logo size={140} animated /><Tarja text="Quem vai jogar?" /></div>
        <ul class="tv-players" data-testid="tv-players">
          <For each={s().players}>{(x, i) => (
            <li class={x.online ? '' : 'away'} style={at(i())}><Face player={x} class="mid" /><span class="tv-tag">{x.name}</span></li>
          )}</For>
          <li class="tv-seat" style={at(s().players.length)} aria-hidden="true"><span class="tv-face mid">＋</span><span class="tv-tag">ENTRE!</span></li>
        </ul>
      </section>
      <Show when={s().party} fallback={
        <Show when={s().ranking?.length}><aside class="tv-side"><h2>🏅 Ranking da família</h2><Ranking list={s().ranking!.slice(0, 5)} /></aside></Show>
      }><aside class="tv-side"><TvParty room={s()} /></aside></Show>
    </div>
  )
}

function TvOver(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const won = () => s().players.filter((x) => s().winners?.includes(x.id)).map((x) => x.name)
  // no fim da Noite de Jogos o pódio é o da noite inteira
  const night = () => (s().party?.done ? standings(s().party!, s().players) : undefined)
  // sempre os próprios jogadores da sala: objeto novo a cada estado refaria a animação do pódio
  const order = () => night()?.map((r) => byId(r.id)!) ?? [...s().players].sort((a, b) => b.score - a.score)
  const row = (id: string) => night()?.find((r) => r.id === id)
  const points = (x: { id: string; score: number }) => (night() ? row(x.id)?.points ?? 0 : x.score)
  const podium = () => order().slice(0, 3)
  const byId = (id: string) => s().players.find((x) => x.id === id)
  const again = () => s().players.filter((x) => x.again)
  return (
    <div class={night() ? 'tv-over night' : 'tv-over'}>
      <Show when={!reducedMotion()}>
        <div class="tv-confetti" aria-hidden="true"><For each={['🎉', '✨', '🎊', '⭐', '🎈', '🥳', '🎉', '✨']}>{(e, i) => <span style={{ '--i': String(i()) }}>{e}</span>}</For></div>
      </Show>
      <section class="tv-podium-wrap">
        <Show when={night()} fallback={<Tarja text={won().length ? names(won()) : 'Ninguém pontuou'} emoji="🏆" testid="tv-winner" />}>
          {(n) => <Tarja text={championText(n())} emoji="👑" testid="tv-champion" />}
        </Show>
        <p class="tv-sub">{lookOf(s().game?.id).emoji} {s().game?.name}<Show when={night() && won().length && won().length < 3}>: {names(won())}</Show></p>
        <ol class="tv-podium">
          <For each={podium()}>{(x, i) => (
            <li class={`p${i() + 1}`}>
              <Show when={i() === 0 && points(x) > 0}><span class="tv-crown big" aria-hidden="true">👑</span></Show>
              <Face player={x} class={i() === 0 ? 'big' : 'mid'} />
              <span class="tv-tag">{x.name}</span>
              <div class="tv-step"><b>{row(x.id)?.place ?? i() + 1}º</b><span class="tv-pts">{points(x)}</span></div>
            </li>
          )}</For>
        </ol>
        <Show when={!night() && order().length > 3}>
          <ol class="tv-rest" start="4"><For each={order().slice(3)}>{(x) => <li><Face player={x} /> {x.name} <b class="tv-pts">{x.score}</b></li>}</For></ol>
        </Show>
      </section>
      <aside class="tv-side">
        <Show when={s().party} fallback={<>
        <h2>🌙 {s().game?.name} hoje</h2>
        <table class="g-rank" data-testid="tv-night">
          <thead><tr><th scope="col">Jogador</th><th scope="col">Vitórias</th><th scope="col">Pontos</th></tr></thead>
          <tbody>
            <For each={s().night ?? []}>{(n, i) => (
              <tr><th scope="row">{['🥇', '🥈', '🥉'][i()] ?? `${i() + 1}º`} {byId(n.id)?.name}</th><td>{n.wins}</td><td>{n.points}</td></tr>
            )}</For>
          </tbody>
        </table>
        <h2>🔁 Jogar de novo</h2>
        <ul class="tv-again" data-testid="tv-again">
          <For each={again()} fallback={<li class="muted">Toque em “Jogar de novo” no celular</li>}>{(x) => <li><Face player={x} /> {x.name}</li>}</For>
        </ul>
        <p class="tv-soon">Próxima partida em breve…</p>
        </>}><TvParty room={s()} /></Show>
      </aside>
    </div>
  )
}
