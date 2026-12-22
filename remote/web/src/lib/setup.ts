import type { GameDef, GameOpt, Player } from './games'

/**
 * Configuração dos jogos (#104): formulário a partir das opções que cada jogo declara
 * no agente, modos de jogar sem celular e quantos jogadores faltam.
 */

export type OptValues = Record<string, unknown>

export const modeLabels: Record<string, { icon: string; label: string; tip: string }> = {
  own: { icon: '📱', label: 'Cada um no seu celular', tip: 'Quem tem celular joga pelo seu' },
  shared: { icon: '🔁', label: 'Celular revezando', tip: 'Um celular passa de mão em mão; a tela pede “passe o celular” e esconde o segredo até a pessoa certa tocar' },
  manual: { icon: '✍️', label: 'Sem celular', tip: 'Quem não tem celular fala a resposta e o anfitrião marca os pontos' },
}

/** Aceita jogadores sem celular (revezando ou marcados pelo anfitrião)? */
export const phoneless = (g: Pick<GameDef, 'modes'>) => !!g.modes?.some((m) => m === 'shared' || m === 'manual')

const SAVED = (id: string) => `hy300.${id}`

/** Padrões do jogo com o que este aparelho usou da última vez (mesma chave de antes do #104). */
export function initialValues(g: GameDef, saved?: string | null): OptValues {
  const out: OptValues = {}
  let old: OptValues = {}
  try { old = JSON.parse(saved ?? (typeof localStorage === 'undefined' ? '{}' : localStorage.getItem(SAVED(g.id)) ?? '{}')) ?? {} } catch { /* usa o padrão */ }
  for (const o of g.options ?? []) out[o.key] = o.key in old && valid(o, old[o.key]) ? old[o.key] : o.default
  return out
}

export function saveValues(id: string, v: OptValues) {
  try { localStorage.setItem(SAVED(id), JSON.stringify(v)) } catch { /* modo privado */ }
}

/** Valor guardado ainda serve para a opção (lista mudou? volta ao padrão). */
function valid(o: GameOpt, v: unknown): boolean {
  switch (o.type) {
    case 'toggle': return typeof v === 'boolean'
    case 'text': case 'line': return typeof v === 'string'
    case 'multi': case 'list': return Array.isArray(v)
    default: return !o.choices?.length || o.source ? typeof v === typeof o.default : o.choices.some((c) => c.value === v)
  }
}

/** A opção aparece (condições when/unless sobre as outras). */
export function visible(o: GameOpt, v: OptValues): boolean {
  for (const [k, list] of Object.entries(o.when ?? {})) if (!list.includes(v[k])) return false
  for (const [k, list] of Object.entries(o.unless ?? {})) if (list.includes(v[k])) return false
  return true
}

/** Problema que impede começar (lista vazia, texto curto...); '' = pode começar. */
export function problem(g: GameDef, v: OptValues): string {
  for (const o of g.options ?? []) {
    if (!visible(o, v)) continue
    const n = Array.isArray(v[o.key]) ? (v[o.key] as unknown[]).length : 0
    if ((o.type === 'list' || o.type === 'multi') && o.min && n < o.min) return `${o.label}: escolha pelo menos ${o.min}`
    if (o.type === 'list' && o.max && n > o.max) return `${o.label}: no máximo ${o.max}`
  }
  return ''
}

/** Quantos jogadores faltam para começar (jogador sem celular conta). */
export const missing = (g: Pick<GameDef, 'min'>, players: Pick<Player, 'id'>[]) => Math.max(0, g.min - players.length)

/** Por que o anfitrião ainda não pode jogar ('' = pode). */
export function blocker(g: GameDef, players: Pick<Player, 'id' | 'manual'>[]): string {
  const n = missing(g, players)
  if (n) return n === 1 ? 'Falta 1 jogador' : `Faltam ${n} jogadores`
  if (g.max && players.length > g.max) return `No máximo ${g.max} jogadores`
  if (!phoneless(g) && players.some((x) => x.manual)) return 'Este jogo precisa que cada um use o próprio celular; tire os jogadores sem celular'
  return ''
}

/** "2 a 12 jogadores" */
export const playersRange = (g: Pick<GameDef, 'min' | 'max'>, cap = 12) => {
  const max = g.max || cap
  return g.min === max ? `${max} jogadores` : `${g.min} a ${max} jogadores`
}

/** Emojis para quem não tem celular. */
export const manualFaces = ['👵', '👴', '🧒', '👧', '👦', '🧑', '👩', '👨', '🐶', '🐱', '🦊', '🐼']
export const manualColors = ['#ff6b6b', '#ffb02e', '#ffd23f', '#6fdc6f', '#4cd1a1', '#5ac8fa', '#b68cff', '#ff8fc7']

/** Continentes do quiz de bandeiras. */
export const CONTINENTS: [string, string][] = [['ams', 'América do Sul'], ['amn', 'América do Norte e Central'], ['eu', 'Europa'], ['af', 'África'], ['as', 'Ásia'], ['oc', 'Oceania']]
/** Baralhos do Quem sou eu? */
export const QS_DECKS: [string, string][] = [['', 'Todos'], ['famosos', 'Famosos'], ['personagens', 'Personagens'], ['filmes', 'Filmes e séries'], ['animais', 'Animais'], ['objetos', 'Objetos'], ['profissoes', 'Profissões']]
