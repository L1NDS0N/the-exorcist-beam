import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Face, Spot, Stamp, Tarja, useAnswered } from '../components/games/Telao'

type Role = 'assassino' | 'detetive' | 'cidadao'
type View = {
  phase: 'night' | 'dawn' | 'day' | 'verdict' | 'end'
  round: number
  alive: string[]
  dead?: string[]
  killers: number
  victim?: string
  out?: string
  voted?: string[]
  tally?: Record<string, number>
  log: string[]
  winner?: 'vila' | 'assassinos'
  roles?: Record<string, Role>
  role?: Role
  mates?: string[]
  seen?: Record<string, boolean>
  mine?: string
  acted?: boolean
  isDead?: boolean
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const roleLabel: Record<Role, string> = { assassino: '🔪 Assassino', detetive: '🕵️ Detetive', cidadao: '🏡 Cidadão' }

function Options(p: { start: (o: unknown) => void }) {
  const [s, setS] = createSignal(120)
  return (
    <div class="g-options">
      <label class="field">Tempo de discussão de dia
        <select value="120" onChange={(e) => setS(Number(e.currentTarget.value))}>
          <For each={[60, 120, 180, 300]}>{(n) => <option value={String(n)}>{n / 60 >= 1 ? `${n / 60} min` : `${n} s`}</option>}</For>
        </select>
      </label>
      <p class="hint" style={{ margin: 0 }}>De 4 a 12. Cada papel aparece só no seu celular. De noite o assassino escolhe a vítima da piscadela e o detetive investiga alguém. De dia, todos discutem e votam quem expulsar. Com 8 ou mais, são 2 assassinos.</p>
      <button class="primary" onClick={() => p.start({ seconds: s() })}>Começar</button>
    </div>
  )
}

/** Lista de pessoas para escolher (vítima, investigado ou voto). */
function Choose(p: P & { ids: string[]; label: string; kind: string; none?: boolean }) {
  return (
    <section class="card">
      <span class="hint">{p.label}</span>
      <div class="fm-pick">
        <For each={p.ids}>{(id) => <button class="opt" aria-pressed={view(p).mine === id && view(p).acted ? 'true' : 'false'} onClick={() => p.link.act(p.kind, id)}>{nameOf(p, id)}</button>}</For>
        <Show when={p.none}><button class="opt" aria-pressed={view(p).acted && !view(p).mine ? 'true' : 'false'} onClick={() => p.link.act(p.kind, '')}>Ninguém</button></Show>
      </div>
    </section>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const others = () => v().alive.filter((id) => id !== me())
  return (
    <>
      <Show when={v().role}>
        <section class={`card fm-role dt-${v().role}`} data-testid="dt-role">
          <strong>{roleLabel[v().role!]}{v().isDead ? ' (fora do jogo)' : ''}</strong>
          <Show when={v().role === 'assassino'}><p>{v().mates?.length ? `Seu comparsa: ${v().mates!.map((id) => nameOf(p, id)).join(', ')}.` : 'Você age sozinho.'} De noite, escolha quem recebe a piscadela. De dia, disfarce!</p></Show>
          <Show when={v().role === 'detetive'}><p>Toda noite investigue uma pessoa. Use o que descobrir para guiar a vila, sem se expor.</p></Show>
          <Show when={v().role === 'cidadao'}><p>Observe, discuta e vote para expulsar o assassino.</p></Show>
          <Show when={Object.keys(v().seen ?? {}).length}><p class="hint">🔎 {Object.entries(v().seen!).map(([id, k]) => `${nameOf(p, id)}: ${k ? 'ASSASSINO' : 'inocente'}`).join(' · ')}</p></Show>
        </section>
      </Show>
      <Show when={!v().isDead}>
        <Show when={v().phase === 'night'}>
          <Show when={v().role === 'assassino'}><Choose {...p} kind="kill" label="🌙 Quem recebe a piscadela?" ids={others().filter((id) => !v().mates?.includes(id))} /></Show>
          <Show when={v().role === 'detetive'}>
            <Show when={!v().acted} fallback={<p class="nv-status">Você investigou {nameOf(p, v().mine)}. Durma bem…</p>}>
              <Choose {...p} kind="inspect" label="🔎 Quem você investiga esta noite?" ids={others()} />
            </Show>
          </Show>
          <Show when={v().role === 'cidadao'}><p class="nv-status">😴 A vila dorme… feche os olhos.</p></Show>
        </Show>
        <Show when={v().phase === 'day'}>
          <Choose {...p} kind="vote" none label={v().acted ? 'Voto registrado (pode trocar)' : '☀️ Quem a vila deve expulsar?'} ids={others()} />
          <Show when={p.room.control}><button class="g-skip" onClick={() => p.link.act('skip')}>Encerrar a discussão</button></Show>
        </Show>
      </Show>
      <Show when={v().isDead && v().phase !== 'end'}><p class="nv-status">👻 Você está fora. Assista sem dar dicas!</p></Show>
      <ul class="bb-words dt-log"><For each={v().log.slice(-3)}>{(l) => <li>{l}</li>}</For></ul>
      <Show when={v().phase === 'end'}>
        <section class="card"><strong>{v().winner === 'vila' ? '🎉 A vila venceu' : '🔪 Os assassinos venceram'}</strong>
          <ul><For each={Object.entries(v().roles ?? {})}>{([id, r]) => <li>{nameOf(p, id)}: {roleLabel[r]}</li>}</For></ul>
        </section>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'day' ? v().voted : undefined))
  const now = () => v().log.at(-1) ?? ''
  return (
    <div class={`tv-center dt-tv ${v().phase === 'night' ? 'dark' : ''}`}>
      <p class="muted">Rodada {v().round} · {v().killers} assassino(s) à solta · {v().alive.length} vivos</p>
      <Show when={v().phase === 'night'}><Tarja emoji="🌙" text="A vila dorme… só o assassino e o detetive agem" /></Show>
      <Show when={v().phase === 'dawn'}>
        <Show when={v().victim} fallback={<Tarja emoji="☀️" text="Ninguém caiu esta noite!" />}>
          <Spot room={p.room} id={v().victim} stamp="PISCADELA!" burnt />
        </Show>
      </Show>
      <Show when={v().phase === 'day'}><Tarja emoji="🗣️" text="Discutam e votem no celular: quem é o assassino?" /></Show>
      <Show when={v().phase === 'verdict'}>
        <Show when={v().out} fallback={<Tarja emoji="⚖️" text="Empate: ninguém saiu" />}>
          <Spot room={p.room} id={v().out} stamp="EXPULSO" tone="yellow" />
        </Show>
      </Show>
      <Show when={v().phase === 'end'}>
        <Tarja emoji={v().winner === 'vila' ? '🎉' : '🔪'} text={v().winner === 'vila' ? 'A vila venceu!' : 'Os assassinos venceram!'} />
        <ul class="bb-words"><For each={Object.entries(v().roles ?? {})}>{([id, r]) => <li>{nameOf(p, id)}: <b>{roleLabel[r]}</b></li>}</For></ul>
      </Show>
      <p class="dt-narra" data-testid="dt-narra">{now()}</p>
      <ul class="fm-team">
        <For each={p.room.players.filter((x) => v().alive.includes(x.id) || v().dead?.includes(x.id))}>{(x) => (
          <li class={v().dead?.includes(x.id) ? 'dt-dead' : ''}><Face player={x} /> {x.name}
            <Show when={v().tally?.[x.id]}> <Stamp text={`${v().tally![x.id]} voto(s)`} tone="red" /></Show>
          </li>
        )}</For>
      </ul>
    </div>
  )
}

export const detetive: GameUI = { Phone, Tv, Options }
