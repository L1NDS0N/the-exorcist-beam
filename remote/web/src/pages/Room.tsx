import { For, Match, Show, Switch, createEffect, createSignal } from 'solid-js'
import { gameUIs } from '../games'
import { Chunk } from '../components/Lazy'
import { me } from '../lib/auth'
import { cleanCode, gamesApi, lookOf, names, saveNick, savedNick, validNick, type GameDef } from '../lib/games'
import { useRoom, type RoomLink } from '../lib/room'
import { notify, toast } from '../lib/store'
import { Avatar } from '../components/Avatar'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'
import { RoomQR, Scoreboard, Timer } from '../components/games/Parts'
import { AIPanel, RoomSocial, useAIPlayer } from '../components/games/Social'

/**
 * /sala/CODIGO: o celular do jogador. Logado, fica dentro do painel (aba Jogos, shell = true);
 * convidado sem conta, numa tela própria só com a sala.
 */
export function Room(p: { code: string; shell?: boolean }) {
  const [step, setStep] = createSignal<'checking' | 'nick' | 'in' | 'code'>('checking')
  const [err, setErr] = createSignal('')
  const code = p.code
  const check = () => gamesApi.info(code).then((r) => setStep(r.known ? 'in' : 'nick')).catch((e: Error) => { setErr(e.message.trim()); setStep('code') })
  if (code.length === 4) check(); else setStep('code')

  let nick!: HTMLInputElement, box!: HTMLInputElement
  const join = async (e: Event) => {
    e.preventDefault()
    setErr('')
    try { await gamesApi.join(code, nick.value); saveNick(nick.value.trim()); setStep('in') } catch (x) { setErr((x as Error).message.trim()) }
  }
  const gate = () => (
    <Switch>
      <Match when={step() === 'nick'}>
        <h1 class="brand-title">Sala {code}</h1>
        <form class="opts" onSubmit={join}>
          <input ref={nick} value={savedNick()} placeholder="Seu apelido" aria-label="Seu apelido" maxlength={16} autocomplete="nickname" autofocus required />
          <button class="primary" type="submit">Entrar no jogo</button>
        </form>
      </Match>
      <Match when={step() === 'code'}>
        <h1 class="brand-title">Entrar em uma sala</h1>
        <form class="opts" onSubmit={(e) => { e.preventDefault(); location.href = `/sala/${box.value}` }}>
          <input ref={box} class="code" placeholder="ABCD" aria-label="Código da sala" minlength={4} maxlength={4} autocomplete="off" autocapitalize="characters" autofocus required
            onInput={(e) => { e.currentTarget.value = cleanCode(e.currentTarget.value) }} />
          <button class="primary" type="submit">Entrar</button>
        </form>
      </Match>
      <Match when={step() === 'checking'}><div class="skeleton g-gate-skel" aria-busy="true" /></Match>
    </Switch>
  )
  return (
    <>
      <Show when={step() === 'in'} fallback={
        p.shell
          ? <section class="card g-gate">{gate()}<Show when={err()}><p class="error" role="alert">{err()}</p></Show></section>
          : <div class="login"><div class="card login-card"><Logo size={72} />{gate()}<Show when={err()}><p class="error" role="alert">{err()}</p></Show></div></div>
      }>
        <Table code={code} shell={p.shell} />
      </Show>
      <Show when={!p.shell && toast()}><div class="toast" role="status">{toast()}</div></Show>
    </>
  )
}

function Table(p: { code: string; shell?: boolean }) {
  const link = useRoom(p.code, false)
  const ui = () => gameUIs[link.state()?.game?.id ?? '']
  const back = () => { location.href = '/' }
  const leave = () => { if (confirm('Sair da sala?')) link.send({ type: 'leave' }) }
  // apelido de jogo guardado neste navegador: aplica uma vez ao entrar
  let nickSent = false
  createEffect(() => link.state()?.you, (you) => {
    const want = savedNick()
    const mine = link.state()?.players.find((x) => x.id === you)
    if (!you || nickSent || !want || !mine) return
    nickSent = true
    if (mine.name !== want) link.send({ type: 'nick', data: want })
  })
  const s = () => link.state()
  const look = () => lookOf(s()?.game?.id)
  useAIPlayer(link)
  return (
    <div class={p.shell ? 'g-room' : 'g-phone g-room'}>
      <header class={p.shell ? 'card g-roombar' : 'top g-roombar'}>
        <h1>
          <span class="g-roomemoji" aria-hidden="true">{s()?.phase === 'playing' ? look().emoji : '🎲'}</span>
          Sala {p.code}
          <Show when={s()?.phase === 'playing'}><small> · {s()!.game?.name}</small></Show>
        </h1>
        <div class="g-roomactions">
          <Timer deadline={s()?.deadline} skew={link.skew()} />
          <Show when={!link.closed() && s() && s()!.you === s()!.host && me()}><ProjectButton code={p.code} /></Show>
          <Show when={!link.closed()}><button class="g-leave" onClick={leave}>Sair</button></Show>
        </div>
      </header>
      <Show when={!link.online() && !link.closed()}><div class="offline" role="status">Conectando…</div></Show>
      <div class={p.shell ? 'g-roombody' : 'main g-roombody'}>
        <Show when={!link.closed()} fallback={
          <section class="card"><h2>{link.closed()}</h2>
            <Show when={me()}><button class="primary" onClick={back}>Voltar ao painel</button></Show>
          </section>
        }>
          <Show when={s()} fallback={<><section class="card skeleton g-skel" aria-busy="true" /><section class="card skeleton g-skel tall" aria-busy="true" /></>}>{(st) => (
            <Switch>
              <Match when={st().phase === 'lobby'}><Lobby link={link} /></Match>
              <Match when={st().phase === 'playing'}>
                <Chunk><Show when={ui()} keyed>{(u) => <u.Phone room={st()} link={link} />}</Show></Chunk>
              </Match>
              <Match when={st().phase === 'over'}><Over link={link} /></Match>
            </Switch>
          )}</Show>
        </Show>
        <Show when={!link.closed() && s()}><RoomSocial link={link} /></Show>
      </div>
    </div>
  )
}

/** Abre o telão desta sala no projetor (só o anfitrião logado). */
function ProjectButton(p: { code: string }) {
  const run = async () => {
    try { await gamesApi.project(p.code); notify('Telão aberto no projetor 📽️') } catch (e) { notify((e as Error).message.trim()) }
  }
  return <AsyncButton class="primary g-project" testid="project" run={run}><Icon name="cast" /> Projetar</AsyncButton>
}

/** Como a pessoa quer ser chamada nos jogos; fica salvo neste navegador. */
function NickEditor(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const mine = () => s().players.find((x) => x.id === s().you)
  const [edit, setEdit] = createSignal(false)
  let box!: HTMLInputElement
  const save = (e: Event) => {
    e.preventDefault()
    const v = box.value.trim().replace(/\s+/g, ' ')
    if (v && !validNick(v)) return notify('Apelido: de 1 a 16 letras ou números')
    saveNick(v)
    p.link.send({ type: 'nick', data: v })
    setEdit(false)
  }
  return (
    <Show when={edit()} fallback={
      <div class="g-nick">
        <span class="hint">Nos jogos você é</span> <b data-testid="my-nick">{mine()?.name}</b>
        <button class="g-nick-edit" data-tip="Trocar o apelido de jogo" aria-label="Trocar o apelido de jogo" onClick={() => setEdit(true)}><Icon name="pencil" /></button>
      </div>
    }>
      <form class="g-nick" onSubmit={save}>
        <input ref={box} value={mine()?.name ?? ''} aria-label="Apelido nos jogos" placeholder="Como quer ser chamado" maxlength={16} autofocus />
        <button class="primary" type="submit">Salvar</button>
      </form>
    </Show>
  )
}

function Lobby(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  return (
    <>
      <section class="card g-card">
        <CardHead title="Na sala" icon="users" info="Quem está conectado aparece aqui. O apelido de jogo vale só nas salas; o ranking da família continua pelo nome da conta." />
        <NickEditor link={p.link} />
        <ul class="online-list g-players" data-testid="players">
          <For each={s().players}>{(x) => (
            <li class={x.online ? '' : 'away'}>
              <Avatar name={x.name} />
              <span>{x.name}{x.id === s().you ? ' (você)' : ''}</span>
              <span class="hint">{x.id === s().host ? '👑 anfitrião' : x.ai ? '🤖 IA' : x.guest ? 'convidado' : ''}{x.muted ? ' · 🔇' : ''}</span>
              <Show when={s().control && x.id !== s().you && !x.ai}>
                <button data-tip={x.muted ? `Deixar ${x.name} falar` : `Silenciar ${x.name}`} class="g-kick" aria-label={x.muted ? `Deixar ${x.name} falar` : `Silenciar ${x.name}`}
                  onClick={() => p.link.send({ type: 'mute', id: x.id })}><Icon name={x.muted ? 'volUp' : 'mute'} /></button>
              </Show>
              <Show when={s().control && x.id !== s().you}>
                <button data-tip={`Remover ${x.name}`} class="g-kick" aria-label={`Remover ${x.name}`} onClick={() => p.link.send({ type: 'kick', id: x.id })}><Icon name="close" /></button>
              </Show>
            </li>
          )}</For>
        </ul>
      </section>
      <Show when={s().control} fallback={<section class="card g-card"><p class="muted" style={{ margin: 0 }}>⏳ Esperando o anfitrião escolher o jogo…</p></section>}>
        <GamePicker link={p.link} />
        <AIPanel link={p.link} />
      </Show>

      <section class="card g-card g-invite">
        <CardHead title="Chamar mais gente" icon="qrcode" info="Aponte a câmera para o QR ou mande o link. Convidado entra só com um apelido, sem conta." />
        <RoomQR code={s().code} />
        <Show when={me()}><a class="g-link" href={`/tv?sala=${s().code}`} target="_blank">Abrir o telão neste navegador</a></Show>
      </section>
      <Show when={s().control}><button class="danger g-end" onClick={() => confirm('Encerrar a sala para todos?') && p.link.send({ type: 'end' })}>Encerrar a sala</button></Show>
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
    <section class="card g-card">
      <CardHead title="Escolha o jogo" icon="dice" info="Toque num jogo para ver as opções e começar. Com a partida rolando, use Projetar para levar a mesa ao projetor." />
      <div class="g-games">
        <For each={s().games} fallback={<p class="hint" style={{ margin: 0 }}>Nenhum jogo disponível ainda.</p>}>{(g) => (
          <div class={`g-game ${open() === g.id ? 'on' : ''}`} style={{ '--accent': lookOf(g.id).color }}>
            <button class="opt" disabled={s().players.length < g.min} data-testid="game-item" onClick={() => pick(g)}>
              <span class="g-emoji" aria-hidden="true">{lookOf(g.id).emoji}</span>
              <span><b>{g.name}</b><br /><span class="g-about">{s().players.length < g.min ? `Precisa de ${g.min} jogadores` : g.about}</span></span>
            </button>
            <Show when={open() === g.id && gameUIs[g.id]?.Options} keyed>{(Options) => <Chunk><Options start={(o) => start(g, o)} /></Chunk>}</Show>
          </div>
        )}</For>
      </div>
    </section>
  )
}

function Over(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const won = () => s().players.filter((x) => s().winners?.includes(x.id))
  const mine = () => s().players.find((x) => x.id === s().you)
  return (
    <>
      <section class="card g-card g-over">
        <span class="g-cup" aria-hidden="true">🏆</span>
        <h2 data-testid="result">{won().some((x) => x.id === s().you) ? 'Você venceu! 🏆' : won().length ? `Vitória de ${names(won().map((x) => x.name))} 🏆` : 'Ninguém pontuou desta vez'}</h2>
        <Scoreboard players={s().players} you={s().you} />
      </section>
      <button class={mine()?.again ? 'g-again on' : 'g-again'} data-testid="again" aria-pressed={mine()?.again ? 'true' : 'false'}
        onClick={() => p.link.send({ type: 'again' })}>🔁 {mine()?.again ? 'Quero jogar de novo!' : 'Jogar de novo'}</button>
      <Show when={s().control} fallback={<p class="muted">Esperando o anfitrião…</p>}>
        <button class="primary" onClick={() => p.link.send({ type: 'lobby' })}>Jogar outra</button>
      </Show>
    </>
  )
}
