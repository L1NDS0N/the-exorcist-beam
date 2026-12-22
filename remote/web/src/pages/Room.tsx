import { For, Match, Show, Switch, createSignal } from 'solid-js'
import { gameUIs } from '../games'
import { Chunk } from '../components/Lazy'
import { me } from '../lib/auth'
import { cleanCode, gamesApi, names, type GameDef } from '../lib/games'
import { useRoom, type RoomLink } from '../lib/room'
import { toast } from '../lib/store'
import { Avatar } from '../components/Avatar'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'
import { RoomQR, Scoreboard, Timer } from '../components/games/Parts'

/** /sala/CODIGO: o celular do jogador, com ou sem conta. */
export function Room(p: { code: string }) {
  const [step, setStep] = createSignal<'checking' | 'nick' | 'in' | 'code'>('checking')
  const [err, setErr] = createSignal('')
  const code = p.code
  const check = () => gamesApi.info(code).then((r) => setStep(r.known ? 'in' : 'nick')).catch((e: Error) => { setErr(e.message.trim()); setStep('code') })
  if (code.length === 4) check(); else setStep('code')

  let nick!: HTMLInputElement, box!: HTMLInputElement
  const join = async (e: Event) => {
    e.preventDefault()
    setErr('')
    try { await gamesApi.join(code, nick.value); setStep('in') } catch (x) { setErr((x as Error).message.trim()) }
  }
  return (
    <>
      <Show when={step() === 'in'} fallback={
        <div class="login"><div class="card login-card">
          <Logo size={72} />
          <Switch>
            <Match when={step() === 'nick'}>
              <h1 class="brand-title">Sala {code}</h1>
              <form class="opts" onSubmit={join}>
                <input ref={nick} placeholder="Seu apelido" aria-label="Seu apelido" maxlength={16} autocomplete="nickname" autofocus required />
                <button data-tip="Entrar na sala com este nome" class="primary" type="submit">Entrar no jogo</button>
              </form>
            </Match>
            <Match when={step() === 'code'}>
              <h1 class="brand-title">Entrar em uma sala</h1>
              <form class="opts" onSubmit={(e) => { e.preventDefault(); location.href = `/sala/${box.value}` }}>
                <input ref={box} class="code" placeholder="ABCD" aria-label="Código da sala" minlength={4} maxlength={4} autocomplete="off" autocapitalize="characters" autofocus required
                  onInput={(e) => { e.currentTarget.value = cleanCode(e.currentTarget.value) }} />
                <button data-tip="Entrar" class="primary" type="submit">Entrar</button>
              </form>
            </Match>
          </Switch>
          <Show when={err()}><p class="error" role="alert">{err()}</p></Show>
        </div></div>
      }>
        <Table code={code} />
      </Show>
      <Show when={toast()}><div class="toast" role="status">{toast()}</div></Show>
    </>
  )
}

function Table(p: { code: string }) {
  const link = useRoom(p.code, false)
  const ui = () => gameUIs[link.state()?.game?.id ?? '']
  const back = () => { location.href = '/' }
  const leave = () => { if (confirm('Sair da sala?')) link.send({ type: 'leave' }) }
  return (
    <div class="g-phone">
      <header class="top">
        <h1>Sala {p.code}</h1>
        <Timer deadline={link.state()?.deadline} skew={link.skew()} />
        <Show when={!link.closed()}><button data-tip="Sair" class="g-leave" onClick={leave}>Sair</button></Show>
      </header>
      <Show when={!link.online() && !link.closed()}><div class="offline" role="status">Conectando…</div></Show>
      <main class="main">
        <Show when={!link.closed()} fallback={
          <section class="card"><h2>{link.closed()}</h2>
            <Show when={me()}><button data-tip="Voltar ao painel" class="primary" onClick={back}>Voltar ao painel</button></Show>
          </section>
        }>
          <Show when={link.state()}>{(s) => (
            <Switch>
              <Match when={s().phase === 'lobby'}><Lobby link={link} /></Match>
              <Match when={s().phase === 'playing'}>
                <Chunk><Show when={ui()} keyed>{(u) => <u.Phone room={s()} link={link} />}</Show></Chunk>
              </Match>
              <Match when={s().phase === 'over'}><Over link={link} /></Match>
            </Switch>
          )}</Show>
        </Show>
      </main>
    </div>
  )
}

function Lobby(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  return (
    <>
      <section class="card">
        <h2>Na sala</h2>
        <ul class="online-list" data-testid="players">
          <For each={s().players}>{(x) => (
            <li class={x.online ? '' : 'away'}>
              <Avatar name={x.name} />
              <span>{x.name}{x.id === s().you ? ' (você)' : ''}</span>
              <span class="hint">{x.id === s().host ? 'anfitrião' : x.guest ? 'convidado' : ''}</span>
              <Show when={s().control && x.id !== s().you}>
                <button data-tip={`Remover ${x.name}`} class="g-kick" aria-label={`Remover ${x.name}`} onClick={() => p.link.send({ type: 'kick', id: x.id })}><Icon name="close" /></button>
              </Show>
            </li>
          )}</For>
        </ul>
      </section>
      <Show when={s().control} fallback={<p class="muted">Esperando o anfitrião escolher o jogo…</p>}>
        <GamePicker link={p.link} />
      </Show>
      <details class="card">
        <summary>Chamar mais gente</summary>
        <RoomQR code={s().code} />
        <Show when={me()}><a class="g-link" href={`/tv?sala=${s().code}`} target="_blank">Abrir o telão neste navegador</a></Show>
      </details>
      <Show when={s().control}><button data-tip="Encerrar a sala" class="danger" style={{ padding: '10px' }} onClick={() => confirm('Encerrar a sala para todos?') && p.link.send({ type: 'end' })}>Encerrar a sala</button></Show>
    </>
  )
}

/** Escolha do jogo e das opções (só o anfitrião vê). */
function GamePicker(p: { link: RoomLink }) {
  const [open, setOpen] = createSignal<string | null>(null)
  const s = () => p.link.state()!
  const start = (g: GameDef, options?: unknown) => p.link.send({ type: 'start', game: g.id, options })
  const pick = (g: GameDef) => (gameUIs[g.id]?.Options ? setOpen(open() === g.id ? null : g.id) : start(g))
  return (
    <section class="card">
      <h2>Escolha o jogo</h2>
      <For each={s().games} fallback={<p class="hint" style={{ margin: 0 }}>Nenhum jogo disponível ainda.</p>}>{(g) => (
        <>
          <button data-tip={g.about ?? g.name} class={`opt ${open() === g.id ? 'on' : ''}`} disabled={s().players.length < g.min} data-testid="game-item" onClick={() => pick(g)}>
            <span><b>{g.name}</b><br /><span class="g-about">{s().players.length < g.min ? `Precisa de ${g.min} jogadores` : g.about}</span></span>
          </button>
          <Show when={open() === g.id && gameUIs[g.id].Options} keyed>{(Options) => <Chunk><Options start={(o) => start(g, o)} /></Chunk>}</Show>
        </>
      )}</For>
    </section>
  )
}

function Over(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const won = () => s().players.filter((x) => s().winners?.includes(x.id))
  return (
    <>
      <section class="card">
        <h2 data-testid="result">{won().some((x) => x.id === s().you) ? 'Você venceu! 🏆' : won().length ? `Vitória de ${names(won().map((x) => x.name))} 🏆` : 'Ninguém pontuou desta vez'}</h2>
        <Scoreboard players={s().players} you={s().you} />
      </section>
      <Show when={s().control} fallback={<p class="muted">Esperando o anfitrião…</p>}>
        <button data-tip="Voltar à escolha de jogos" class="primary" onClick={() => p.link.send({ type: 'lobby' })}>Jogar outra</button>
      </Show>
    </>
  )
}
