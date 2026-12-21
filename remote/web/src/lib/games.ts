import { req } from './api'

/** Estado da sala, enviado inteiro pelo projetor a cada mudança. */
export type Player = { id: string; name: string; guest: boolean; online: boolean; score: number }
export type GameDef = { id: string; name: string; about: string; min: number }
export type Rank = { name: string; guest?: boolean; points: number; wins: number; matches: number }
export type RoomState = {
  code: string
  phase: 'lobby' | 'playing' | 'over'
  host: string
  /** Vazio no telão. */
  you?: string
  control: boolean
  players: Player[]
  game?: GameDef
  winners?: string[]
  now: number
  deadline?: number
  /** Estado do jogo, sob medida para quem vê (o telão nunca recebe segredos). */
  view?: unknown
  games?: GameDef[]
  ranking?: Rank[]
}
export type RoomInfo = { code: string; host: string; players: number; game?: string }

const room = (code: string) => `/api/games/room/${encodeURIComponent(code)}`
export const gamesApi = {
  list: () => req<{ games: GameDef[]; rooms: RoomInfo[]; ranking: Rank[] }>('GET', '/api/games'),
  create: () => req<{ code: string }>('POST', '/api/games/rooms'),
  info: (code: string) => req<{ code: string; known: boolean }>('GET', room(code)),
  join: (code: string, nick: string) => req<void>('POST', `${room(code)}/join`, { nick }),
  qr: (code: string) => req<{ link: string; rows: string[] }>('GET', `${room(code)}/qr`),
  socket: (code: string, tv: boolean) => `${room(code)}/ws${tv ? '?tv=1' : ''}`,
}

/** "/sala/kxpt" -> "KXPT"; outras páginas -> null. */
export function roomInPath(path: string): string | null {
  const m = path.match(/^\/sala(?:\/([^/]*))?\/?$/)
  return m ? cleanCode(m[1] ?? '') : null
}

export const cleanCode = (v: string) => v.toUpperCase().replace(/[^A-Z]/g, '').slice(0, 4)

/** Posição de cada jogador (0 = primeiro). Empate mantém a ordem de chegada. */
export function places(players: Pick<Player, 'id' | 'score'>[]): Record<string, number> {
  const order = players.map((p, i) => ({ id: p.id, score: p.score, i })).sort((a, b) => b.score - a.score || a.i - b.i)
  return Object.fromEntries(order.map((p, i) => [p.id, i]))
}

/** Segundos que faltam, no relógio do projetor (skew = relógio dele menos o nosso). */
export function secondsLeft(deadline: number | undefined, now: number, skew: number): number {
  return deadline ? Math.max(0, Math.ceil((deadline - now - skew) / 1000)) : 0
}

/** "Ana", "Ana e Bia", "Ana, Bia e Caio". */
export function names(list: string[]): string {
  return list.length < 2 ? (list[0] ?? '') : `${list.slice(0, -1).join(', ')} e ${list[list.length - 1]}`
}
