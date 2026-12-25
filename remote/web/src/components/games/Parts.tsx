import { ShareButtons } from '../ShareButtons'
import { For, Show, createEffect, createSignal, onCleanup } from 'solid-js'
import { gamesApi, lookOf, places, secondsLeft, type GameDef, type Player, type Rank } from '../../lib/games'
import { onlineUsers } from '../../lib/live'
import { Avatar } from '../Avatar'
import { Empty } from '../Empty'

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

const qrPath = (rows: string[]) => rows.map((r, y) => [...r].map((c, x) => (c === '1' ? `M${x} ${y}h1v1h-1z` : '')).join('')).join('')
function useRoomQR(code: () => string) {
  const [qr, setQr] = createSignal<{ link: string; rows: string[] } | null>(null)
  createEffect(code, (c) => { gamesApi.qr(c).then(setQr).catch(() => {}) })
  return qr
}
const QRDraw = (p: { rows: string[] }) => (
  <svg class="g-qrsvg" viewBox={`-2 -2 ${p.rows.length + 4} ${p.rows.length + 4}`} role="img" aria-label="QR para entrar na sala" shape-rendering="crispEdges">
    <path d={qrPath(p.rows)} fill="#000" />
  </svg>
)

/** QR da sala, só o desenho (faixa do telão). */
export function RoomQR(p: { code: string; bare?: boolean }) {
  const qr = useRoomQR(() => p.code)
  return <Show when={qr()}>{(q) => <figure class="g-qr"><QRDraw rows={q().rows} /></figure>}</Show>
}

/** Convite no cabeçalho (coluna esquerda): copiar, compartilhar, abrir o telão. */
export function InviteActions(p: { code: string; tv?: boolean }) {
  const qr = useRoomQR(() => p.code)
  return (
    <Show when={qr()}>{(q) => (
      <div class="g-invactions">
        <ShareButtons url={q().link} qr={q().rows} title={`Sala ${p.code}`} text={`Entre na sala ${p.code} para jogar comigo:`} />
        <Show when={p.tv}><a class="g-link" href={`/tv?sala=${p.code}`} target="_blank">Abrir o telão neste navegador</a></Show>
      </div>
    )}</Show>
  )
}

/** QR do convite (coluna direita); no celular é miniatura e amplia ao tocar. */
export function InviteQR(p: { code: string }) {
  const qr = useRoomQR(() => p.code)
  const [big, setBig] = createSignal(false)
  return (
    <Show when={qr()}>{(q) => (
      <figure class={`g-invqr${big() ? ' big' : ''}`} data-testid="room-qr">
        <button class="g-qrbtn" aria-expanded={big() ? 'true' : 'false'} data-tip={big() ? 'Reduzir o QR' : 'Ampliar o QR'} aria-label={big() ? 'Reduzir o QR' : 'Ampliar o QR'} onClick={() => { setBig(!big()) }}>
          <QRDraw rows={q().rows} />
        </button>
        <figcaption>{q().link}</figcaption>
      </figure>
    )}</Show>
  )
}

const hearts = (n: number, max: number) => '❤️'.repeat(Math.max(0, n)) + '🖤'.repeat(Math.max(0, max - n))

/** Vidas de cada pessoa, com a vez em destaque e quem saiu riscado. */
export function Lives(p: { players: Player[]; lives: Record<string, number>; max: number; turn?: string }) {
  return (
    <ul class="bb-lives" data-testid="lives">
      <For each={p.players}>{(x) => (
        <li class={`${p.turn === x.id ? 'turn' : ''} ${(p.lives[x.id] ?? 0) <= 0 ? 'out' : ''}`}>
          <span>{x.name}</span> <span aria-label={`${p.lives[x.id] ?? 0} vidas`}>{hearts(p.lives[x.id] ?? 0, p.max)}</span>
        </li>
      )}</For>
    </ul>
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

/** Ranking geral (soma de todas as partidas), com filtro por jogo e detalhe por pessoa. */
export function Ranking(p: { list: Rank[]; games?: GameDef[] }) {
  const [game, setGame] = createSignal('')
  const [open, setOpen] = createSignal('')
  const pics = () => Object.fromEntries(onlineUsers().map((u) => [u.name, u.picture]))
  const nameOf = (id: string) => p.games?.find((g) => g.id === id)?.name ?? id
  const played = () => [...new Set(p.list.flatMap((r) => Object.keys(r.games ?? {})))].sort((a, b) => nameOf(a).localeCompare(nameOf(b)))
  const rows = () => {
    const g = game()
    if (!g) return p.list
    return p.list.filter((r) => r.games?.[g]).map((r) => ({ ...r, ...r.games![g] }))
      .sort((a, b) => b.wins - a.wins || b.points - a.points || a.name.localeCompare(b.name))
  }
  return (
    <Show when={p.list.length} fallback={<Empty icon="trophy" text="Ninguém no ranking ainda" hint="Ele aparece depois da primeira partida" />}>
      <Show when={played().length}>
        <div class="g-rankchips" role="tablist" aria-label="Filtrar por jogo">
          <button role="tab" class="chip" aria-selected={game() === '' ? 'true' : 'false'} onClick={() => setGame('')}>Todos os jogos</button>
          <For each={played()}>{(id) => (
            <button role="tab" class="chip" aria-selected={game() === id ? 'true' : 'false'} onClick={() => setGame(id)}>{lookOf(id).emoji} {nameOf(id)}</button>
          )}</For>
        </div>
      </Show>
      <table class="g-rank" data-testid="ranking">
        <thead><tr><th scope="col">Jogador</th><th scope="col">Vitórias</th><th scope="col">Pontos</th></tr></thead>
        <tbody>
          <For each={rows()}>{(r, i) => (
            <>
              <tr class={!game() && r.games ? 'g-rankrow' : ''} onClick={() => !game() && r.games && setOpen(open() === r.name ? '' : r.name)}>
                <th scope="row"><span class="g-rankwho">{['🥇', '🥈', '🥉'][i()] ?? `${i() + 1}º`} <Avatar name={r.name} picture={pics()[r.name]} /> {r.name}<Show when={r.guest}><small> convidado</small></Show></span></th>
                <td>{r.wins}</td><td>{r.points}</td>
              </tr>
              <Show when={!game() && open() === r.name && r.games}>
                <tr class="g-rankdetail"><td colspan={3}>
                  <For each={Object.entries(r.games!).sort((a, b) => b[1].points - a[1].points)}>{([id, g]) => (
                    <span class="g-rankgame">{lookOf(id).emoji} {nameOf(id)}: <b>{g.points}</b> pts · {g.wins} 🏆</span>
                  )}</For>
                </td></tr>
              </Show>
            </>
          )}</For>
        </tbody>
      </table>
    </Show>
  )
}
