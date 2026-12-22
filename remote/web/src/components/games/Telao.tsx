import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import { auraOf, faceOf, leaderOf, places, type Player, type RoomState } from '../../lib/games'
import { answered, setAnswered, setSpot, spot, statusOf } from '../../lib/telao'
import { sfx } from '../../lib/sound'
import { RoomQR } from './Parts'

/**
 * Peças do visual do telão (issue #59): gibi + fliperama. Tudo em CSS; as animações
 * somem com movimento reduzido.
 */

/** Rosto de alguém: foto do Google/perfil ou um emoji sortido (fixo pelo nome). */
export function Face(p: { player: Pick<Player, 'name' | 'picture'>; class?: string }) {
  const [broken, setBroken] = createSignal(false)
  return (
    <span class={`tv-face ${p.class ?? ''}`} aria-hidden="true">
      <Show when={p.player.picture && !broken()} fallback={<span class="tv-emoji">{faceOf(p.player.name)}</span>}>
        <img src={p.player.picture} alt="" referrerpolicy="no-referrer" onError={() => setBroken(true)} />
      </Show>
    </span>
  )
}

/** Carimbo torto ("STOP!", "KABUM!", "+100"). */
export function Stamp(p: { text: string; tone?: 'red' | 'yellow' | 'green' }) {
  createEffect(() => p.text, (t, prev) => { if (t && t !== prev) sfx('stamp') })
  return <strong class={`tv-stamp ${p.tone ?? 'red'}`}>{p.text}</strong>
}

/**
 * Jogador em destaque: foto grande com "pulo" na entrada, nome em tarja e um carimbo.
 * Enquanto está na tela, o avatar dele na faixa do topo cresce.
 */
export function Spot(p: { room: RoomState; id?: string; stamp?: string; tone?: 'red' | 'yellow' | 'green'; burnt?: boolean; caption?: string }) {
  const who = () => p.room.players.find((x) => x.id === p.id)
  createEffect(() => p.id, (id) => { setSpot(id) })
  onCleanup(() => setSpot(undefined))
  return (
    <Show when={who()} keyed>{(x) => (
      <figure class={`tv-spot ${p.burnt ? 'burnt' : ''}`} data-testid="tv-spot">
        <Face player={x} class="big" />
        <figcaption><span class="tv-tag">{x.name}</span><Show when={p.caption}><small>{p.caption}</small></Show></figcaption>
        <Show when={p.stamp}><Stamp text={p.stamp!} tone={p.tone} /></Show>
      </figure>
    )}</Show>
  )
}

/** Diz à faixa do topo quem já respondeu (ponto verde) enquanto o componente vive. */
export function useAnswered(ids: () => string[] | undefined) {
  createEffect(ids, (v) => { setAnswered(v) })
  onCleanup(() => setAnswered(undefined))
}

/** Título amarelo em tarja preta torta: legível em qualquer fundo. */
export function Tarja(p: { text: string; emoji?: string; testid?: string }) {
  return <h1 class="tv-tarja"><Show when={p.emoji}><span aria-hidden="true">{p.emoji} </span></Show><span data-testid={p.testid}>{p.text}</span></h1>
}

/**
 * Faixa do topo, sempre visível: jogadores na ordem do placar (anima ao ultrapassar),
 * coroa no líder, aura de vitórias seguidas e, no canto, o código da sala com o QR.
 */
export function TopBar(p: { room: RoomState }) {
  const players = () => p.room.players
  const place = () => places(players())
  const leader = () => (p.room.phase === 'lobby' ? undefined : leaderOf(players()))
  createEffect(leader, (id, prev) => { if (id && prev && id !== prev) sfx('crown') })
  // a aura apaga com um "puf" quando a sequência quebra
  const [puffed, setPuffed] = createSignal<string[]>([])
  let timer: number | undefined
  createEffect(() => players().map((x) => `${x.id}:${x.streak ?? 0}`).join(','), (_, prev) => {
    if (prev === undefined) return
    const before = Object.fromEntries(prev.split(',').filter(Boolean).map((s) => s.split(':')))
    const gone = players().filter((x) => Number(before[x.id] ?? 0) >= 2 && !(x.streak ?? 0)).map((x) => x.id)
    if (!gone.length) return
    sfx('puff')
    setPuffed(gone)
    clearTimeout(timer)
    timer = window.setTimeout(() => setPuffed([]), 900)
  })
  onCleanup(() => clearTimeout(timer))
  return (
    <header class="tv-top">
      <ol class="tv-roster" data-testid="board" style={{ '--n': String(players().length) }}>
        <For each={players()}>{(x) => (
          <li data-player={x.id} style={{ '--i': String(place()[x.id] ?? 0) }}
            class={`${auraOf(x.streak) ? `aura ${auraOf(x.streak)}` : ''} ${spot() === x.id ? 'spot' : ''} ${puffed().includes(x.id) ? 'puff' : ''}`}>
            <span class="tv-ava">
              <Show when={leader() === x.id}><span class="tv-crown" aria-label="Líder">👑</span></Show>
              <Face player={x} />
              <i class={`tv-dot ${statusOf(x, answered())}`} />
              <Show when={(x.streak ?? 0) >= 2}><b class="tv-streak" aria-label={`${x.streak} vitórias seguidas`}>{x.streak}🔥</b></Show>
            </span>
            <span class="tv-tag">{x.name}</span>
            <b class="tv-pts">{x.score}</b>
          </li>
        )}</For>
      </ol>
      <div class="tv-corner">
        <strong data-testid="tv-code">{p.room.code}</strong>
        <RoomQR code={p.room.code} bare />
      </div>
    </header>
  )
}
