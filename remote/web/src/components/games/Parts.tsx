import { ShareButtons } from '../ShareButtons'
import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import { gamesApi, places, secondsLeft, type Player, type Rank } from '../../lib/games'
import { Avatar } from '../Avatar'

/** Contagem regressiva da rodada. */
export function Timer(p: { deadline?: number; skew: number }) {
  const [now, setNow] = createSignal(Date.now())
  const t = setInterval(() => setNow(Date.now()), 250)
  onCleanup(() => clearInterval(t))
  const left = () => secondsLeft(p.deadline, now(), p.skew)
  return (
    <Show when={p.deadline}>
      <span class={`g-timer ${left() <= 10 ? 'hurry' : ''}`} role="timer" data-testid="timer">{left()}</span>
    </Show>
  )
}

/** QR da sala, desenhado em SVG a partir das linhas do projetor. */
export function RoomQR(p: { code: string; /** Só o desenho (faixa do telão). */ bare?: boolean }) {
  const [qr, setQr] = createSignal<{ link: string; rows: string[] } | null>(null)
  createEffect(() => p.code, (code) => { gamesApi.qr(code).then(setQr).catch(() => {}) })
  const path = (rows: string[]) => rows.map((r, y) => [...r].map((c, x) => (c === '1' ? `M${x} ${y}h1v1h-1z` : '')).join('')).join('')
  return (
    <Show when={qr()}>{(q) => (
      <figure class="g-qr">
        <svg viewBox={`-2 -2 ${q().rows.length + 4} ${q().rows.length + 4}`} role="img" aria-label="QR para entrar na sala" shape-rendering="crispEdges">
          <path d={path(q().rows)} fill="#000" />
        </svg>
        <Show when={!p.bare}>
          <figcaption>{q().link}</figcaption>
          <ShareButtons url={q().link} qr={q().rows} title={`Sala ${p.code}`} text={`Entre na sala ${p.code} para jogar comigo:`} />
        </Show>
      </figure>
    )}</Show>
  )
}

/** Placar ao vivo: as linhas trocam de lugar com animação (só CSS). */
export function Scoreboard(p: { players: Player[]; you?: string; mark?: string; markLabel?: string }) {
  const place = () => places(p.players)
  return (
    <ol class="g-board" data-testid="board" style={{ '--n': String(p.players.length) }}>
      <For each={p.players}>{(x) => (
        <li data-player={x.id} class={`${x.online ? '' : 'away'} ${x.id === p.you ? 'you' : ''}`} style={{ '--i': String(place()[x.id]) }}>
          <Avatar name={x.name} />
          <span class="g-name">{x.name}<Show when={x.id === p.mark}><small> {p.markLabel}</small></Show></span>
          <b>{x.score}</b>
        </li>
      )}</For>
    </ol>
  )
}

/** Ranking da família (soma de todas as partidas). */
export function Ranking(p: { list: Rank[] }) {
  return (
    <Show when={p.list.length} fallback={<p class="hint" style={{ margin: 0 }}>O ranking aparece depois da primeira partida.</p>}>
      <table class="g-rank" data-testid="ranking">
        <thead><tr><th scope="col">Jogador</th><th scope="col">Vitórias</th><th scope="col">Pontos</th></tr></thead>
        <tbody>
          <For each={p.list}>{(r, i) => (
            <tr><th scope="row">{['🥇', '🥈', '🥉'][i()] ?? `${i() + 1}º`} {r.name}<Show when={r.guest}><small> convidado</small></Show></th><td>{r.wins}</td><td>{r.points}</td></tr>
          )}</For>
        </tbody>
      </table>
    </Show>
  )
}
