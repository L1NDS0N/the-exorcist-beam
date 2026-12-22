import { For, Show, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Face, Spot, Stamp, Tarja, useAnswered } from '../components/games/Telao'

type Phase = 'team' | 'vote' | 'mission' | 'reveal' | 'lamp' | 'hunt' | 'end'
type View = {
  phase: Phase
  leader: string
  house: number
  size: number
  need: number
  results: ('limpa' | 'assombrada')[] | null
  rejects: number
  team?: string[]
  voted?: string[]
  played?: string[]
  votes?: Record<string, boolean>
  haunts: number
  prev?: string[]
  ghosts: number
  medium: boolean
  winner?: 'equipe' | 'fantasmas'
  why?: string
  roles?: Record<string, 'fantasma' | 'medium' | 'equipe'>
  role?: 'fantasma' | 'medium' | 'equipe'
  friends?: string[]
  clue?: string
  seen?: Record<string, boolean>
  myVote?: boolean
  myCard?: boolean
  myHunt?: string
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
const names = (p: P, ids?: string[]) => (ids ?? []).map((id) => nameOf(p, id)).join(', ')
const roleLabel = { fantasma: '👻 Fantasma', medium: '🔮 Médium', equipe: '🔦 Caça-fantasmas' }

function Options(p: { start: (o: unknown) => void }) {
  const [medium, setMedium] = createSignal(true)
  return (
    <div class="g-options">
      <label class="field"><span><input type="checkbox" checked={medium()} onChange={(e) => setMedium(e.currentTarget.checked)} /> Com Médium (sabe um fantasma; se a equipe vencer, os fantasmas tentam possuí-lo)</span></label>
      <p class="hint" style={{ margin: 0 }}>De 4 a 12. Cada papel aparece só no seu celular. O líder monta a equipe, todos votam e, na casa, os fantasmas podem assombrar em segredo. Casa limpa dá ao próximo líder uma lanterna para espiar alguém. Três casas decidem.</p>
      <button class="primary" onClick={() => p.start({ medium: medium() })}>Começar</button>
    </div>
  )
}

function Houses(p: P) {
  return (
    <ol class="fm-houses" data-testid="fm-houses">
      <For each={[0, 1, 2, 3, 4]}>{(i) => {
        const r = () => view(p).results?.[i]
        return <li class={r() ?? (i === view(p).house ? 'now' : '')} aria-label={`Casa ${i + 1}: ${r() ?? 'pendente'}`}>{r() === 'limpa' ? '🏠' : r() === 'assombrada' ? '👻' : i + 1}</li>
      }}</For>
    </ol>
  )
}

/** Seleção de pessoas (equipe, lanterna, caça). */
function Pick(p: P & { ids: string[]; max: number; label: string; onDone: (ids: string[]) => void }) {
  const [sel, setSel] = createSignal<string[]>([])
  const toggle = (id: string) => setSel((s) => (s.includes(id) ? s.filter((x) => x !== id) : p.max === 1 ? [id] : s.length < p.max ? [...s, id] : s))
  return (
    <section class="card">
      <span class="hint">{p.label}</span>
      <div class="fm-pick">
        <For each={p.ids}>{(id) => <button class="opt" aria-pressed={(sel().includes(id)) ? 'true' : 'false'} onClick={() => toggle(id)}>{nameOf(p, id)}</button>}</For>
      </div>
      <button class="primary" disabled={sel().length !== p.max} onClick={() => p.onDone(sel())}>Confirmar ({sel().length}/{p.max})</button>
    </section>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const all = () => Object.keys(v().roles ?? {})
  const leader = () => v().leader === me()
  return (
    <>
      <Show when={v().role}>
        <section class={`card fm-role ${v().role}`} data-testid="fm-role">
          <strong>{roleLabel[v().role!]}</strong>
          <Show when={v().role === 'fantasma'}><p>{v().friends?.length ? `Os outros fantasmas: ${names(p, v().friends)}` : 'Você é o único fantasma.'} Assombre as casas sem ser descoberto.</p></Show>
          <Show when={v().role === 'medium'}><p>Você sabe: <b>{nameOf(p, v().clue)}</b> é fantasma. Ajude sem se entregar!</p></Show>
          <Show when={v().role === 'equipe'}><p>Limpe as casas e desconfie de todo mundo.</p></Show>
          <Show when={Object.keys(v().seen ?? {}).length}><p class="hint">🔦 Lanterna: {Object.entries(v().seen!).map(([id, h]) => `${nameOf(p, id)} ${h ? 'assombrou' : 'limpou'}`).join(' · ')}</p></Show>
        </section>
      </Show>
      <Houses {...p} />
      <Show when={v().phase === 'team'}>
        <Show when={leader()} fallback={<p class="nv-status">{nameOf(p, v().leader)} está montando a equipe da casa {v().house + 1}…</p>}>
          <Pick {...p} ids={p.room.players.map((x) => x.id)} max={v().size} label={`Você é o líder: escolha ${v().size} para a casa ${v().house + 1}`} onDone={(ids) => p.link.act('team', ids)} />
        </Show>
      </Show>
      <Show when={v().phase === 'vote'}>
        <section class="card">
          <span class="hint">Equipe de {nameOf(p, v().leader)}: <b>{names(p, v().team)}</b>. Aprova? (recusas seguidas: {v().rejects}/3)</span>
          <div class="g-two">
            <button class="opt" aria-pressed={(v().myVote === true) ? 'true' : 'false'} onClick={() => p.link.act('vote', true)}>👍 Aprovo</button>
            <button class="opt" aria-pressed={(v().myVote === false) ? 'true' : 'false'} onClick={() => p.link.act('vote', false)}>👎 Recuso</button>
          </div>
        </section>
      </Show>
      <Show when={v().phase === 'mission'}>
        <Show when={v().team?.includes(me())} fallback={<p class="nv-status">A equipe está dentro da casa… 🏚️</p>}>
          <section class="card">
            <span class="hint">Na casa: escolha em segredo</span>
            <div class="g-two">
              <button class="opt" aria-pressed={(v().myCard === false) ? 'true' : 'false'} onClick={() => p.link.act('card', false)}>🔦 Limpar</button>
              <Show when={v().role === 'fantasma'}><button class="opt" aria-pressed={(v().myCard === true) ? 'true' : 'false'} onClick={() => p.link.act('card', true)}>👻 Assombrar</button></Show>
            </div>
          </section>
        </Show>
      </Show>
      <Show when={v().phase === 'lamp'}>
        <Show when={leader()} fallback={<p class="nv-status">{nameOf(p, v().leader)} está usando a lanterna 🔦</p>}>
          <Pick {...p} ids={(v().prev ?? []).filter((id) => id !== me())} max={1} label="Lanterna: espie a escolha de alguém da última equipe" onDone={(ids) => p.link.act('lamp', ids[0])} />
        </Show>
      </Show>
      <Show when={v().phase === 'hunt'}>
        <Show when={v().role === 'fantasma'} fallback={<p class="nv-status">Os fantasmas estão caçando o Médium… 😱</p>}>
          <Pick {...p} ids={p.room.players.map((x) => x.id).filter((id) => id !== me() && !v().friends?.includes(id))} max={1} label="Quem é o Médium? (combine com os outros fantasmas)" onDone={(ids) => p.link.act('hunt', ids[0])} />
        </Show>
      </Show>
      <Show when={v().phase === 'end'}>
        <section class="card"><strong>{v().winner === 'fantasmas' ? '👻 Os fantasmas venceram' : '🔦 A equipe venceu'}</strong><p>{v().why}</p>
          <ul><For each={all()}>{(id) => <li>{nameOf(p, id)}: {roleLabel[v().roles![id]]}</li>}</For></ul>
        </section>
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'vote' ? v().voted : v().phase === 'mission' ? v().played : undefined))
  const last = () => v().results?.at(-1)
  return (
    <div class="tv-center fm-tv">
      <Houses {...p} />
      <p class="muted">{v().ghosts} fantasma(s) escondido(s){v().medium ? ' · tem um Médium' : ''} · recusas seguidas {v().rejects}/3</p>
      <Show when={v().phase === 'team' || v().phase === 'lamp'}>
        <Spot room={p.room} id={v().leader} caption={v().phase === 'lamp' ? 'usa a lanterna 🔦' : `monta a equipe de ${v().size} para a casa ${v().house + 1}${v().need > 1 ? ' (precisa de 2 assombros)' : ''}`} />
      </Show>
      <Show when={v().phase === 'vote' || v().phase === 'mission'}>
        <Tarja emoji={v().phase === 'vote' ? '🗳️' : '🏚️'} text={v().phase === 'vote' ? 'Aprovam a equipe?' : 'A equipe entrou na casa…'} />
        <ul class="fm-team"><For each={v().team ?? []}>{(id) => { const x = p.room.players.find((y) => y.id === id); return x ? <li><Face player={x} /> {x.name}</li> : null }}</For></ul>
      </Show>
      <Show when={v().phase === 'reveal'}>
        <Tarja emoji={last() === 'limpa' ? '🏠' : '👻'} text={last() === 'limpa' ? 'Casa limpa!' : 'Casa assombrada!'} />
        <Show when={v().haunts >= 0} fallback={<p>Três equipes recusadas: os fantasmas tomaram a casa.</p>}>
          <Stamp text={`${v().haunts} assombro(s)`} tone={v().haunts ? 'red' : 'green'} />
        </Show>
      </Show>
      <Show when={v().votes && (v().phase === 'mission' || v().phase === 'team' || v().phase === 'reveal')}>
        <ul class="bb-words"><For each={Object.entries(v().votes ?? {})}>{([id, yes]) => <li class={yes ? '' : 'no'}>{nameOf(p, id)} {yes ? '👍' : '👎'}</li>}</For></ul>
      </Show>
      <Show when={v().phase === 'hunt'}><Tarja emoji="😱" text="Os fantasmas caçam o Médium!" /></Show>
      <Show when={v().phase === 'end'}>
        <Tarja emoji={v().winner === 'fantasmas' ? '👻' : '🔦'} text={v().winner === 'fantasmas' ? 'Fantasmas venceram!' : 'A equipe venceu!'} />
        <p>{v().why}</p>
        <ul class="bb-words"><For each={Object.entries(v().roles ?? {})}>{([id, r]) => <li>{nameOf(p, id)}: <b>{roleLabel[r]}</b></li>}</For></ul>
      </Show>
    </div>
  )
}

export const fantasma: GameUI = { Phone, Tv, Options }
