import { For, Show, createSignal } from 'solid-js'
import { lookOf, type GameDef, type GameMode, type Player } from '../../lib/games'
import { blocker } from '../../lib/setup'
import { aiPlays, artOf, categories, grouped, levelLabel, metaOf, type Category } from '../../lib/catalog'
import type { IconName } from '../../lib/icons'
import { Icon } from '../Icon'
import '../../games/games.css'

const modeInfo: Record<GameMode, { icon: IconName; tip: string }> = {
  own: { icon: 'phone', tip: 'Cada um no próprio celular' },
  shared: { icon: 'refresh', tip: 'Dá para revezar um celular' },
  manual: { icon: 'mic', tip: 'O anfitrião marca por quem está sem celular' },
}

/** Jogos da sala por categoria, com filtro e busca. */
export function GameGrid(p: { games: GameDef[]; /** sem a lista (fora da sala), os cartões não dizem quem falta */ players?: Player[]; onOpen: (id: string) => void }) {
  const [cat, setCat] = createSignal<Category | ''>('')
  const [q, setQ] = createSignal('')
  const present = () => categories.filter((c) => p.games.some((g) => metaOf(g.id).cat === c.id))
  return (
    <>
      <Show when={p.games.length > 6}>
        <div class="g-filter">
          <input class="g-search" type="search" placeholder="Buscar jogo" aria-label="Buscar jogo" value={q()} onInput={(e) => setQ(e.currentTarget.value)} />
          <div class="g-chips" role="toolbar" aria-label="Categorias">
            <button class={cat() === '' ? 'g-chip on' : 'g-chip'} aria-pressed={cat() === '' ? 'true' : 'false'} onClick={() => setCat('')}>Todos</button>
            <For each={present()}>{(c) => (
              <button class={cat() === c.id ? 'g-chip on' : 'g-chip'} aria-pressed={cat() === c.id ? 'true' : 'false'} onClick={() => setCat(cat() === c.id ? '' : c.id)}>{c.label}</button>
            )}</For>
          </div>
        </div>
      </Show>
      <For each={grouped(p.games, cat(), q())} fallback={<p class="hint" style={{ margin: '8px 0 0' }}>{p.games.length ? 'Nenhum jogo com esse filtro.' : 'Nenhum jogo disponível ainda.'}</p>}>{(c) => (
        <div class="g-cat">
          <h3 class="g-cat-title"><span aria-hidden="true">{c.emoji}</span>{c.label}<span class="g-cat-n">{c.games.length}</span></h3>
          <div class="g-games">
            <For each={c.games}>{(g) => <GameCard game={g} players={p.players} onOpen={() => p.onOpen(g.id)} />}</For>
          </div>
        </div>
      )}</For>
    </>
  )
}

/** Cartão de um jogo: arte, nome, resumo e selos de requisitos. */
function GameCard(p: { game: GameDef; players?: Player[]; onOpen: () => void }) {
  const g = () => p.game
  const m = () => metaOf(g().id)
  const look = () => lookOf(g().id)
  const [broken, setBroken] = createSignal(false)
  const why = () => p.players && blocker(g(), p.players)
  const range = () => { const max = g().max || 12; return g().min === max ? `${max}` : `${g().min}–${g().max ? max : '12+'}` }
  return (
    <div class="g-game" style={{ '--accent': look().color, '--ray1': look().rays[0], '--ray2': look().rays[1] }}>
      <button class="g-gamebtn" data-testid="game-item" onClick={p.onOpen}>
        <span class="g-art" aria-hidden="true">
          <Show when={!broken()} fallback={<span class="g-emoji">{look().emoji}</span>}>
            <img src={artOf(g().id)} alt="" width="56" height="56" loading="lazy" decoding="async" onError={() => setBroken(true)} />
          </Show>
        </span>
        <span class="g-info">
          <b class="g-name">{g().name}</b>
          <span class="g-about">{g().about}</span>
          <span class="g-badges">
            <span class="g-badge"><Icon name="users" />{range()}</span>
            <span class="g-badge"><Icon name="clock" />~{m().min} min</span>
            <span class={`g-badge lv${m().level}`}><Icon name="gauge" />{levelLabel[m().level]}</span>
            <Show when={m().net}><span class="g-badge"><Icon name="wifi" />Internet</span></Show>
            <Show when={aiPlays(g().id)}><span class="g-badge ai"><Icon name="robot" />IA joga</span></Show>
          </span>
          <Show when={why()}><span class="g-status">{why()}</span></Show>
        </span>
      </button>
      <Show when={p.players}><span class="g-modes">
        <For each={g().modes?.length ? g().modes : ['own' as GameMode]}>{(md) => (
          <button type="button" class="g-mode" tabindex="-1" data-tip={modeInfo[md].tip} aria-label={modeInfo[md].tip}><Icon name={modeInfo[md].icon} /></button>
        )}</For>
      </span></Show>
    </div>
  )
}
