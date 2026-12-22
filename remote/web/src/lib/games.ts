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
  /** Abre o telão desta sala na tela do projetor (só o anfitrião). */
  project: (code: string) => req<{ link: string }>('POST', `${room(code)}/project`),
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

/** Cara de cada jogo no telão e na sala: emoji e cor de destaque. */
export const gameLook: Record<string, { emoji: string; color: string }> = {
  adedanha: { emoji: '🛑', color: '#ff7a59' },
  megasenha: { emoji: '🔤', color: '#f6d58e' },
  naval: { emoji: '🚢', color: '#5ac8fa' },
  velha: { emoji: '❌', color: '#b68cff' },
  quemsou: { emoji: '🙈', color: '#ff8fc7' },
  bomba: { emoji: '💣', color: '#ff5f5f' },
  quiz: { emoji: '⚡', color: '#ffd23f' },
}
export const lookOf = (id?: string) => gameLook[id ?? ''] ?? { emoji: '🎲', color: '#b68cff' }

/** Apelido de jogo guardado neste navegador (vale para todas as salas). */
const NICK = 'hy300.nick'
export const savedNick = () => { try { return localStorage.getItem(NICK) ?? '' } catch { return '' } }
export const saveNick = (v: string) => { try { v ? localStorage.setItem(NICK, v) : localStorage.removeItem(NICK) } catch { /* modo privado */ } }
/** Mesmas regras do agente: 1 a 16 letras, números, espaço, ponto, _ ou -. */
export const validNick = (v: string) => /^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,15}$/u.test(v.trim().replace(/\s+/g, ' '))
