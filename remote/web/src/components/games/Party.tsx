import { For, Show, createSignal } from 'solid-js'
import { lookOf, type RoomState } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { grouped, metaOf } from '../../lib/catalog'
import { blocker } from '../../lib/setup'
import { moveTo } from '../../lib/sort'
import { PARTY_MAX, PARTY_MIN, championText, currentGame, leadText, medal, nextBlocker, progress, standings } from '../../lib/party'
import { CardHead } from '../CardHead'
import { IconBtn } from '../IconBtn'
import { Sheet } from '../Sheet'
import { SortList } from '../SortList'

const INFO = 'Vários jogos em sequência com um campeão geral. Cada jogo dá 3, 2 e 1 ponto para os três primeiros; empatados dividem o lugar e quem fez zero não pontua. Só conta o jogo da vez jogado até o fim. O ranking da família segue igual.'

/** Noite de Jogos no celular: classificação, próximo jogo e, para o anfitrião, montar, pular e encerrar. */
export function PartyCard(p: { link: RoomLink; onPlay: (id: string) => void }) {
  const s = () => p.link.state()!
  const [setup, setSetup] = createSignal(false)
  const rows = () => standings(s().party!, s().players)
  const next = () => currentGame(s().party)
  const why = () => nextBlocker(s().party!, s().games, s().players)
  const send = (kind: string, data?: unknown) => p.link.send({ type: 'party', kind, data })
  return (
    <Show when={s().party || s().control}>
      <section class="card g-card g-party" data-testid="party">
        <CardHead title="Noite de Jogos" icon="trophy" info={INFO} />
        <Show when={s().party} fallback={<p class="hint">Escolha alguns jogos e descubra o campeão da noite.</p>}>
          <Show when={next()} fallback={<p class="g-party-now" data-testid="party-champion">👑 {championText(rows())}</p>}>
            <p class="g-party-now"><span class="hint">{progress(s().party!)}</span> {lookOf(next()!.id).emoji} {next()!.name}</p>
          </Show>
          <Show when={leadText(rows())} fallback={<ol class="g-party-table"><Program room={s()} name="g-name" /></ol>}>
            <ol class="g-party-table" data-testid="party-table">
              <For each={rows()} keyed={(r) => r.id}>{(r) => (
                <li class={r().id === s().you ? 'you' : ''}>
                  <span>{medal(r())}</span><span class="g-name">{r().name}</span>
                  <Show when={r().gain}><small>+{r().gain}</small></Show><b>{r().points}</b>
                </li>
              )}</For>
            </ol>
          </Show>
          <Show when={next() && why()}><p class="hint" role="status">{next()!.name}: {why()}</p></Show>
        </Show>
        <Show when={s().control}>
          <Show when={next()} fallback={
            <div class="g-party-btns">
              <button class={s().party ? '' : 'primary'} onClick={() => setSetup(true)}>{s().party ? 'Montar outra noite' : 'Montar a noite'}</button>
              <Show when={s().party}><button onClick={() => send('end')}>Fechar o resultado</button></Show>
            </div>
          }>
            <button class="primary g-party-next" onClick={() => p.onPlay(next()!.id)}>Próximo: {next()!.name}</button>
            <div class="g-party-btns">
              <button data-tip={`Deixa ${next()!.name} de fora da noite`} onClick={() => send('skip', next()!.id)}>Pular</button>
              <button onClick={() => confirm('Encerrar a noite agora? Vence quem está na frente.') && send('end')}>Encerrar a noite</button>
            </div>
          </Show>
        </Show>
      </section>
      <Show when={setup()}><PartySetup room={s()} onClose={() => setSetup(false)} start={(ids) => { send('start', ids); setSetup(false) }} /></Show>
    </Show>
  )
}

/** Antes do primeiro ponto, a lista de jogos diz mais que um placar zerado. */
const Program = (p: { room: RoomState; name: string }) => (
  <For each={p.room.party!.games}>{(g, i) => <li class={i() < p.room.party!.at ? 'gone' : ''}><span>{i() + 1}º</span><span class={p.name}>{lookOf(g.id).emoji} {g.name}</span></li>}</For>
)

/** O anfitrião escolhe e ordena os jogos da noite. */
function PartySetup(p: { room: RoomState; onClose: () => void; start: (ids: string[]) => void }) {
  const [ids, setIds] = createSignal<string[]>([])
  const games = () => p.room.games ?? []
  const game = (id: string) => games().find((g) => g.id === id)!
  const toggle = (id: string) => setIds((l) => (l.includes(id) ? l.filter((x) => x !== id) : [...l, id]))
  const full = () => ids().length >= PARTY_MAX
  const minutes = () => ids().reduce((n, id) => n + metaOf(id).min, 0)
  return (
    <Sheet title="Noite de Jogos" onClose={p.onClose}>
      <div class="g-sheet" data-testid="party-setup">
        <Show when={ids().length} fallback={<p class="hint">Toque em {PARTY_MIN} a {PARTY_MAX} jogos, na ordem em que vão jogar.</p>}>
          <SortList class="queue" items={ids()} id={(x) => x} name={(x) => game(x).name} rowClass={() => 'q-item'} rowTestid="party-pick"
            onMove={(id, to) => setIds((l) => moveTo(l, l.indexOf(id), to))}>{(x) => (
            <>
              <span aria-hidden="true">{lookOf(x()).emoji}</span>
              <span class="q-name">{game(x()).name}<Show when={blocker(game(x()), p.room.players)}>{(w) => <small class="g-party-why">{w()}</small>}</Show></span>
              <IconBtn icon="close" tip={`Tirar ${game(x()).name}`} onClick={() => toggle(x())} />
            </>
          )}</SortList>
        </Show>
        <For each={grouped(games(), '', '')}>{(c) => (
          <div class="g-cat">
            <h3 class="g-cat-title"><span aria-hidden="true">{c.emoji}</span>{c.label}</h3>
            <div class="g-party-chips">
              <For each={c.games}>{(g) => (
                <button class={ids().includes(g.id) ? 'g-chip on' : 'g-chip'} aria-pressed={ids().includes(g.id) ? 'true' : 'false'}
                  disabled={full() && !ids().includes(g.id)} onClick={() => toggle(g.id)}>{lookOf(g.id).emoji} {g.name}</button>
              )}</For>
            </div>
          </div>
        )}</For>
        <div class="g-party-go">
          <button class="primary" disabled={ids().length < PARTY_MIN} onClick={() => p.start(ids())}>Iniciar a noite</button>
          <span class="hint">{ids().length < PARTY_MIN ? `Escolha pelo menos ${PARTY_MIN} jogos` : `${ids().length} jogos, cerca de ${minutes()} min${full() ? ' (máximo de jogos)' : ''}`}</span>
        </div>
      </div>
    </Sheet>
  )
}

const TV_ROWS = 6 // cabem na lateral em 1024x600

/** Lateral do telão entre as partidas: classificação geral e o que vem depois. */
export function TvParty(p: { room: RoomState }) {
  const party = () => p.room.party!
  const rows = () => standings(party(), p.room.players)
  const next = () => currentGame(party())
  const why = () => nextBlocker(party(), p.room.games, p.room.players)
  return (
    <div class="tv-party" data-testid="tv-party">
      <h2>🌙 Noite de Jogos</h2>
      <ol>
        <Show when={leadText(rows())} fallback={<Program room={p.room} name="tv-party-name" />}><For each={rows().slice(0, TV_ROWS)} keyed={(r) => r.id}>{(r) => (
          <li><span>{medal(r())}</span><span class="tv-party-name">{r().name}</span><Show when={r().gain}><small>+{r().gain}</small></Show><b class="tv-pts">{r().points}</b></li>
        )}</For></Show>
      </ol>
      <Show when={leadText(rows()) && rows().length > TV_ROWS}><p class="tv-party-more">e mais {rows().length - TV_ROWS}</p></Show>
      <Show when={next()} fallback={<p class="tv-party-next"><b>👑 {championText(rows())}</b></p>}>{(g) => (
        <p class="tv-party-next"><small>{progress(party())}, a seguir</small><b data-testid="tv-party-next">{lookOf(g().id).emoji} {g().name}</b><Show when={why()}><small>{why()}</small></Show></p>
      )}</Show>
    </div>
  )
}

/** Durante a partida: quem lidera a noite e o próximo jogo, em uma linha. */
export function TvPartyLine(p: { room: RoomState }) {
  const party = () => p.room.party!
  const after = () => party().games[party().at + (party().on ? 1 : 0)]
  const text = () => [party().on ? progress(party()) : 'Jogo avulso', leadText(standings(party(), p.room.players)), after() ? `depois: ${after()!.name}` : 'último da noite'].filter(Boolean).join(' · ')
  return <p class="tv-party-line" data-testid="tv-party-line">🌙 {text()}</p>
}
