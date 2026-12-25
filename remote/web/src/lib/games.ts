export { cleanCode, roomInPath } from './roompath'
import { req } from './api'

/** Estado da sala, enviado inteiro pelo projetor a cada mudança. */
export type Player = {
  id: string; name: string; guest: boolean; online: boolean; score: number
  /** Foto do Google ou do perfil; sem ela, o telão usa um emoji. */
  picture?: string
  /** Vitórias seguidas nesta sala (passa de um jogo para outro). */
  streak?: number
  /** Pediu "jogar de novo" no fim da partida. */
  again?: boolean
  /** A IA do anfitrião (#68). */
  ai?: boolean
  /** Silenciado pelo anfitrião (sem chat nem reações). */
  muted?: boolean
  /** Sem celular (#104): cadastrado pelo anfitrião, com emoji e cor. */
  manual?: boolean
  emoji?: string
  color?: string
  /** Id do celular que joga por ele (vazio = anfitrião). */
  holder?: string
}
/** Mensagem do chat da sala. */
export type ChatLine = { id: number; from: string; text: string; at: number; kind?: 'img' | 'sound'; url?: string; label?: string }
/** Reação que chega ao vivo (não fica no estado). */
export type Reaction = { from: string; name: string; picture?: string; kind: 'img' | 'sound'; url: string; label?: string; at: number }
export type AIMood = 'zoeira' | 'narrador' | 'dificil'
/** Linha do ranking de um jogo nesta sala (a noite). */
export type NightRank = { id: string; wins: number; points: number }
/** Noite de Jogos: vários jogos em sequência com um placar geral. */
export type PartyState = {
  games: { id: string; name: string }[]
  /** Posição do jogo da vez. */
  at: number
  /** A partida em andamento é a do jogo da vez (senão é avulsa e não conta). */
  on?: boolean
  done?: boolean
  /** gain: pontos ganhos no último jogo. */
  table: { id: string; points: number; gain?: number }[]
}
/** Parâmetro de um jogo (#104), declarado no agente. */
export type GameOpt = {
  key: string; label: string
  type: 'choice' | 'toggle' | 'multi' | 'list' | 'text' | 'line'
  default: unknown
  min?: number; max?: number
  choices?: { value: unknown; label: string }[]
  /** Lista completada pelo navegador (themes, levels, wordcats...). */
  source?: string
  advanced?: boolean
  help?: string
  when?: Record<string, unknown[]>
  unless?: Record<string, unknown[]>
}
export type GameMode = 'own' | 'shared' | 'manual'
export type GameDef = {
  id: string; name: string; about: string; min: number
  max?: number
  modes?: GameMode[]
  rules?: string[]
  examples?: string[]
  options?: GameOpt[]
  /** Respostas digitadas: o anfitrião pode aceitar, recusar e dar o mais perto. */
  judge?: boolean
}
/** Jogador sem celular por quem este celular joga (celular revezando). */
export type Seat = { id: string; view?: unknown }
export type GameStat = { points: number; wins: number; matches: number }
export type Rank = { name: string; guest?: boolean; points: number; wins: number; matches: number; games?: Record<string, GameStat> }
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
  chat?: ChatLine[]
  /** Personalidade da IA; vazio = sem IA na sala. */
  aiMood?: AIMood
  aiId?: string
  /** O que a IA vê do jogo (só no anfitrião, que joga por ela). */
  aiView?: unknown
  /** Jogadores sem celular por quem este celular joga agora. */
  seats?: Seat[]
  games?: GameDef[]
  ranking?: Rank[]
  /** Ranking do jogo que acabou, nesta sala. */
  night?: NightRank[]
  party?: PartyState
}

/** Nome de quem está na sala; vazio para quem já saiu. */
export const nameOf = (p: { room: RoomState }, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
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
  /** Sons de meme do MyInstants (o agente busca, com cache curto). */
  sounds: (code: string, q: string) => req<{ sounds: { title: string; url: string }[] }>('GET', `${room(code)}/sounds?q=${encodeURIComponent(q)}`),

}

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

/** Cara de cada jogo: emoji, cor de destaque e os dois tons dos raios do fundo do telão. */
export type Look = { emoji: string; color: string; rays: [string, string] }
export const gameLook: Record<string, Look> = {
  adedanha: { emoji: '🛑', color: '#ffb02e', rays: ['#e88a00', '#c46f00'] },
  megasenha: { emoji: '🔤', color: '#b68cff', rays: ['#7b3fd1', '#6230b0'] },
  naval: { emoji: '🚢', color: '#5ac8fa', rays: ['#1d3f7a', '#152f5e'] },
  velha: { emoji: '❌', color: '#6fdc6f', rays: ['#2f9e44', '#237a34'] },
  quemsou: { emoji: '🙈', color: '#ff8fc7', rays: ['#e0559b', '#c03f80'] },
  bomba: { emoji: '💣', color: '#ff5f5f', rays: ['#d93636', '#b02424'] },
  quiz: { emoji: '⚡', color: '#ffd23f', rays: ['#2f6fe0', '#2457b8'] },
  bandeiras: { emoji: '🏳️', color: '#4cd1a1', rays: ['#14805e', '#0f6249'] },
  escada: { emoji: '🪜', color: '#b98cff', rays: ['#2a1d55', '#1d143f'] },
  memes: { emoji: '🖼️', color: '#7ee0c3', rays: ['#1f8f74', '#16705a'] },
  oito: { emoji: '🃏', color: '#ff9f6b', rays: ['#a3332a', '#80241d'] },
  royale: { emoji: '🌪️', color: '#7fd4ff', rays: ['#16456e', '#0f3352'] },
  fantasma: { emoji: '👻', color: '#c9b6ff', rays: ['#3b2a6b', '#2b1f52'] },
  mestre: { emoji: '🧙', color: '#f2c46d', rays: ['#6b3f1d', '#522f14'] },
  rabisco: { emoji: '✏️', color: '#ffe066', rays: ['#c2255c', '#a61e4d'] },
  cadeia: { emoji: '📞', color: '#74c0fc', rays: ['#0b7285', '#095c6b'] },
  infiltrado: { emoji: '🎭', color: '#ff6b8a', rays: ['#5a1f3a', '#43162b'] },
  duplas: { emoji: '👯', color: '#ffc94d', rays: ['#1f7a8c', '#165c6a'] },
  detetive: { emoji: '🕵️', color: '#e86a6a', rays: ['#2a2340', '#1c1730'] },
  fuga: { emoji: '🚓', color: '#6fb6ff', rays: ['#1f4f8f', '#163b6b'] },
  pistas: { emoji: '🗝️', color: '#ff7a59', rays: ['#8f2d56', '#6e1f42'] },
  forca: { emoji: '🏚️', color: '#9be29b', rays: ['#2b4a3a', '#1d3528'] },
  bingo: { emoji: '🎱', color: '#ff7ad9', rays: ['#8a1f6b', '#6a1752'] },
  mimica: { emoji: '🤸', color: '#ff9ad5', rays: ['#e8590c', '#c2410c'] },
  grade: { emoji: '🔮', color: '#d0a8ff', rays: ['#4a2a7a', '#b8860b'] },
  batata: { emoji: '🥔', color: '#f0b35a', rays: ['#8a4b12', '#6b390d'] },
  costas: { emoji: '🔄', color: '#8fe3ff', rays: ['#1f6f8b', '#16546a'] },
  stopimg: { emoji: '🔍', color: '#b4f078', rays: ['#3f7a1f', '#2f5c17'] },
  domino: { emoji: '🀄', color: '#f5f5f5', rays: ['#3a3a52', '#2a2a3d'] },
  descarta: { emoji: '🌈', color: '#6fd0ff', rays: ['#1d4f7a', '#123a5c'] },
  termometro: { emoji: '🌡️', color: '#ff8a5b', rays: ['#1c5d99', '#b23a48'] },
  sequencia: { emoji: '🌀', color: '#51cf66', rays: ['#1b4d3e', '#6b2d5c'] },
  letra: { emoji: '🔡', color: '#f0a8ff', rays: ['#3b3b98', '#2c2c7a'] },
  memoria: { emoji: '🎴', color: '#8ce99a', rays: ['#2b6a4a', '#1f5038'] },
  quebracabeca: { emoji: '🧩', color: '#ffd43b', rays: ['#7a4a12', '#5c370d'] },
  proibida: { emoji: '🤐', color: '#ff9f9f', rays: ['#8c2340', '#6b1a31'] },
  mentira: { emoji: '🤥', color: '#ffb3a1', rays: ['#8f2d1f', '#6e2217'] },
  quemfamilia: { emoji: '👪', color: '#ffd98a', rays: ['#a8562a', '#84421f'] },
}
export const lookOf = (id?: string): Look => gameLook[id ?? ''] ?? { emoji: '🎲', color: '#b68cff', rays: ['#4b2f9e', '#3a2480'] }

/** Líder da partida: maior pontuação acima de zero; empate fica com quem chegou antes. */
export function leaderOf(players: Pick<Player, 'id' | 'score'>[]): string | undefined {
  let best: Pick<Player, 'id' | 'score'> | undefined
  for (const p of players) if (p.score > 0 && (!best || p.score > best.score)) best = p
  return best?.id
}

/** Níveis da aura de vitórias seguidas: começa fria e esquenta; 6+ é lendário. */
export const auraLevels = ['gelo', 'aurora', 'brasa', 'inferno', 'lendario'] as const
export type Aura = (typeof auraLevels)[number]
export const auraOf = (streak = 0): Aura | undefined => (streak < 2 ? undefined : auraLevels[Math.min(streak, 6) - 2])

/** Emoji sortido (mas fixo por nome) para quem não tem foto. */
const faces = ['🦊', '🐼', '🐸', '🦁', '🐯', '🐨', '🐵', '🦄', '🐙', '🐧', '🐢', '🦖', '🐝', '🦉', '🐱', '🐶']
export function faceOf(name: string): string {
  let h = 0
  for (const c of name) h = (h * 31 + c.codePointAt(0)!) >>> 0
  return faces[h % faces.length]
}

/** Apelido de jogo guardado neste navegador (vale para todas as salas). */
const NICK = 'hy300.nick'
export const savedNick = () => { try { return localStorage.getItem(NICK) ?? '' } catch { return '' } }
export const saveNick = (v: string) => { try { v ? localStorage.setItem(NICK, v) : localStorage.removeItem(NICK) } catch { /* modo privado */ } }
/** Mesmas regras do agente: 1 a 16 letras, números, espaço, ponto, _ ou -. */
export const validNick = (v: string) => /^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,15}$/u.test(v.trim().replace(/\s+/g, ' '))
