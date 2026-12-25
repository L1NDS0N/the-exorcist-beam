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
import { InviteActions, InviteQR, Scoreboard, Timer } from '../components/games/Parts'
import { AIPanel, RoomSocial, useAIPlayer } from '../components/games/Social'
import { GameSheet, HolderPicker, HostJudge, ManualPlayers, SeatSwitcher } from '../components/games/Setup'
import { GameGrid } from '../components/games/GameGrid'
import { PartyCard } from '../components/games/Party'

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
  const [rules, setRules] = createSignal(false)
  const look = () => lookOf(s()?.game?.id)
  useAIPlayer(link)
  return (
    <div class={p.shell ? 'g-room' : 'g-phone g-room'}>
      <header class={p.shell ? 'card g-roombar' : 'top g-roombar'}>
        <div class="g-roomleft">
        <h1>
          <span class="g-roomemoji" aria-hidden="true">{s()?.phase === 'playing' ? look().emoji : '🎲'}</span>
          Sala {p.code}
          <Show when={s()?.phase === 'playing'}><small> · {s()!.game?.name}</small></Show>
        </h1>
        <div class="g-roomactions">
          <Timer deadline={s()?.deadline} skew={link.skew()} />
          <Show when={s()?.phase === 'playing' && s()!.game}><button class="g-leave with-icon" data-testid="rules" onClick={() => setRules(true)}><Icon name="book" /> Regras</button></Show>
          <Show when={!link.closed() && s() && s()!.you === s()!.host && me()}><ProjectButton code={p.code} /></Show>
          <Show when={!link.closed()}><button class="g-leave" onClick={leave}>Sair</button></Show>
          <span class="info" tabindex={0} role="note" aria-label={INVITE_INFO} data-tip={INVITE_INFO}>i</span>
        </div>
        <Show when={s()?.phase === 'playing' && roleTip(s()!)}><p class="hint g-roomtip" data-testid="role-tip">💡 {roleTip(s()!)}</p></Show>
        <Show when={!link.closed()}><InviteActions code={p.code} tv={!!me()} /></Show>
        </div>
        <Show when={!link.closed()}><InviteQR code={p.code} /></Show>
      </header>
      <Show when={rules() && s()?.game}><GameSheet game={s()!.game!} room={s()!} readOnly onClose={() => setRules(false)} start={() => {}} /></Show>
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
                <Chunk><Show when={ui()} keyed>{(u) => (
                  <SeatSwitcher room={st()} link={link}>{(room, l) => <u.Phone room={room} link={l} />}</SeatSwitcher>
                )}</Show></Chunk>
                <HostJudge link={link} />
                <Show when={st().control}><button class="danger g-end" data-tip="Volta todos para a sala; esta partida não conta no ranking"
                  onClick={() => confirm('Encerrar a partida? Ela não conta no ranking.') && link.send({ type: 'lobby' })}>Encerrar a partida</button></Show>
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

/** Dica curta do papel do jogador, quando o jogo expõe um (view.role). */
const ROLE_TIPS: Record<string, string> = {
  ladrao: 'Você é ladrão: fuja dos policiais andando 1 casa por vez; sua posição aparece no noticiário de tempos em tempos.',
  policia: 'Você é polícia: ande até 2 casas e cerque os ladrões; use as pistas do noticiário.',
}
function roleTip(st: { view?: unknown }): string {
  const role = (st.view as { role?: unknown } | undefined)?.role
  return typeof role === 'string' ? ROLE_TIPS[role] ?? '' : ''
}

const INVITE_INFO = 'Chame mais gente: aponte a câmera para o QR ou mande o link. Convidado entra só com um apelido, sem conta.'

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
  // veio da aba Jogos com um jogo escolhido: abre a ficha dele uma vez
  const [open, setOpen] = createSignal<string | null>(new URLSearchParams(location.search).get('jogo'))
  return (
    <>
      <section class="card g-card">
        <CardHead title="Na sala" icon="users" info="Quem está conectado aparece aqui. O apelido de jogo vale só nas salas; o ranking da família continua pelo nome da conta. Quem está sem celular pode ser incluído pelo anfitrião: joga pelo celular de alguém (revezando) ou é marcado pelo anfitrião, conforme o jogo." />
        <NickEditor link={p.link} />
        <ul class="online-list g-players" data-testid="players">
          <For each={s().players}>{(x) => (
            <li class={x.online ? '' : 'away'}>
              <Show when={x.manual} fallback={<Avatar name={x.name} />}>
                <span class="avatar g-manual-face" style={{ background: x.color }} aria-hidden="true">{x.emoji || '🙂'}</span>
              </Show>
              <span>{x.name}{x.id === s().you ? ' (você)' : ''}</span>
              <span class="hint">{x.id === s().host ? '👑 anfitrião' : x.ai ? '🤖 IA' : x.manual ? 'sem celular' : x.guest ? 'convidado' : ''}{x.muted ? ' · 🔇' : ''}</span>
              <Show when={s().control && x.manual}><HolderPicker link={p.link} id={x.id} /></Show>
              <Show when={s().control && x.id !== s().you && !x.ai && !x.manual}>
                <button data-tip={x.muted ? `Deixar ${x.name} falar` : `Silenciar ${x.name}`} class="g-kick" aria-label={x.muted ? `Deixar ${x.name} falar` : `Silenciar ${x.name}`}
                  onClick={() => p.link.send({ type: 'mute', id: x.id })}><Icon name={x.muted ? 'volUp' : 'mute'} /></button>
              </Show>
              <Show when={s().control && x.id !== s().you}>
                <button data-tip={`Remover ${x.name}`} class="g-kick" aria-label={`Remover ${x.name}`} onClick={() => p.link.send({ type: 'kick', id: x.id })}><Icon name="close" /></button>
              </Show>
            </li>
          )}</For>
        </ul>
        <Show when={s().control}><ManualPlayers link={p.link} /></Show>
      </section>
      <Show when={!s().control}><section class="card g-card"><p class="muted">⏳ Esperando o anfitrião escolher o jogo… Toque num jogo para ler as regras.</p></section></Show>
      <PartyCard link={p.link} onPlay={setOpen} />
      <section class="card g-card">
        <CardHead title="Jogos" icon="dice" info="Toque num jogo para ver regras, modos e exemplos. O anfitrião escolhe as opções e começa; quem está sem celular conta no mínimo de jogadores." />
        <GameGrid games={s().games ?? []} players={s().players} onOpen={setOpen} />
      </section>
      <PlaySheet link={p.link} id={open()} onClose={() => setOpen(null)} />
      <Show when={s().control}><AIPanel link={p.link} /></Show>

      <Show when={s().control}><button class="danger g-end" onClick={() => confirm('Encerrar a sala para todos?') && p.link.send({ type: 'end' })}>Encerrar a sala</button></Show>
    </>
  )
}

/** Ficha do jogo escolhido (#104): abre para todos; só o anfitrião começa. */
function PlaySheet(p: { link: RoomLink; id: string | null; onClose: () => void }) {
  const s = () => p.link.state()!
  const start = async (g: GameDef, options?: unknown) => {
    const ui = gameUIs[g.id]
    const o = g.options?.length && ui?.prepare ? await ui.prepare(options as Record<string, unknown>) : options
    p.link.send({ type: 'start', game: g.id, options: o })
    close()
  }
  const close = () => { p.onClose(); if (location.search) history.replaceState(null, '', location.pathname) }
  const current = () => s().games?.find((g) => g.id === p.id)
  return (
    <Show when={current()} keyed>{(g) => (
      <GameSheet game={g} room={s()} onClose={close} start={(o) => start(g, o)}
        custom={gameUIs[g.id]?.Options ? (go) => { const O = gameUIs[g.id].Options!; return <Chunk><O start={go} /></Chunk> } : undefined} />
    )}</Show>
  )
}

function Over(p: { link: RoomLink }) {
  const s = () => p.link.state()!
  const won = () => s().players.filter((x) => s().winners?.includes(x.id))
  const mine = () => s().players.find((x) => x.id === s().you)
  const [open, setOpen] = createSignal<string | null>(null)
  return (
    <>
      <section class="card g-card g-over">
        <span class="g-cup" aria-hidden="true">🏆</span>
        <h2 data-testid="result">{won().some((x) => x.id === s().you) ? 'Você venceu! 🏆' : won().length ? `Vitória de ${names(won().map((x) => x.name))} 🏆` : 'Ninguém pontuou desta vez'}</h2>
        <Scoreboard players={s().players} you={s().you} />
      </section>
      <Show when={s().party}><PartyCard link={p.link} onPlay={setOpen} /></Show>
      <PlaySheet link={p.link} id={open()} onClose={() => setOpen(null)} />
      <button class={mine()?.again ? 'g-again on' : 'g-again'} data-testid="again" aria-pressed={mine()?.again ? 'true' : 'false'}
        onClick={() => p.link.send({ type: 'again' })}>🔁 {mine()?.again ? 'Quero jogar de novo!' : 'Jogar de novo'}</button>
      <Show when={s().control} fallback={<p class="muted">Esperando o anfitrião…</p>}>
        <button class={s().party && !s().party!.done ? 'g-end' : 'primary'} onClick={() => p.link.send({ type: 'lobby' })}>Jogar outra</button>
      </Show>
    </>
  )
}
