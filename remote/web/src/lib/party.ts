import { names, type GameDef, type PartyState, type Player } from './games'
import { blocker } from './setup'

/** Noite de Jogos: vários jogos em sequência, com pontos por colocação (as contas são do agente). */
export const PARTY_MIN = 2
export const PARTY_MAX = 8

export type PartyRow = { id: string; name: string; points: number; gain: number; place: number }

/** Classificação geral: mais pontos primeiro; empatados dividem o lugar. */
export function standings(party: PartyState, players: Pick<Player, 'id' | 'name'>[]): PartyRow[] {
  const rows = (party.table ?? []).flatMap((r) => {
    const who = players.find((x) => x.id === r.id)
    return who ? [{ id: r.id, name: who.name, points: r.points, gain: r.gain ?? 0 }] : []
  })
  return rows.map((r) => ({ ...r, place: 1 + rows.filter((x) => x.points > r.points).length }))
    .sort((a, b) => a.place - b.place)
}

/** Quem está em primeiro (zero ponto não lidera). */
export const leaders = (rows: PartyRow[]) => rows.filter((r) => r.place === 1 && r.points > 0).map((r) => r.name)

/** "Campeão da noite: Ana", "Empate na noite: Ana e Bia" ou, com mais gente, só quantos empataram. */
export function championText(rows: PartyRow[]): string {
  const l = leaders(rows)
  if (l.length > 2) return `Empate de ${l.length} na noite`
  return l.length ? `${l.length > 1 ? 'Empate na noite' : 'Campeão da noite'}: ${names(l)}` : 'Ninguém pontuou nesta noite'
}

/** "Ana lidera", "Ana e Bia lideram"; vazio antes do primeiro ponto. */
export function leadText(rows: PartyRow[]): string {
  const l = leaders(rows)
  if (l.length > 2) return `${l.length} empatados na frente`
  return l.length ? `${names(l)} ${l.length > 1 ? 'lideram' : 'lidera'}` : ''
}

/** Jogo da vez; vazio sem noite ou quando ela acabou. */
export const currentGame = (p?: PartyState) => (!p || p.done ? undefined : p.games[p.at])

/** "Jogo 2 de 4" */
export const progress = (p: PartyState) => `Jogo ${Math.min(p.at + 1, p.games.length)} de ${p.games.length}`

/** Por que o jogo da vez não pode começar agora ('' = pode). */
export function nextBlocker(p: PartyState, games: GameDef[] | undefined, players: Pick<Player, 'id' | 'manual'>[]): string {
  const g = games?.find((x) => x.id === currentGame(p)?.id)
  return g ? blocker(g, players) : ''
}

/** Medalha ou posição; sem ponto, nada de medalha. */
export const medal = (r: Pick<PartyRow, 'place' | 'points'>) => (r.points ? ['🥇', '🥈', '🥉'][r.place - 1] ?? `${r.place}º` : '–')
