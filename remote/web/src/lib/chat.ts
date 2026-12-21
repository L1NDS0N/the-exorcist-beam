/** Regras do chat e da presença (sem rede nem tela). Nada aqui é gravado. */
export type Online = { name: string; device: 'celular' | 'pc'; picture?: string; since: string }
export type Msg = { id: number; kind: 'chat' | 'reaction' | 'error'; from: string; text: string; at: string }
export type WsEvent =
  | { type: 'presence'; users?: Online[]; at: string }
  | { type: 'chat' | 'reaction' | 'error'; from?: string; text: string; at: string }

export const reactions = [
  { text: '👍', label: 'Curtir' },
  { text: '😂', label: 'Rir' },
  { text: '⏸️', label: 'Pausa aí' },
] as const

/** Só as últimas ficam na memória da aba; fechou o painel, acabou. */
const KEEP = 100
let seq = 0

export function append(list: Msg[], e: Exclude<WsEvent, { type: 'presence' }>): Msg[] {
  return [...list, { id: ++seq, kind: e.type, from: e.from ?? '', text: e.text, at: e.at }].slice(-KEEP)
}

/** Uma pessoa por avatar, mesmo com celular e PC abertos. */
export function people(users: Online[]): Online[] {
  return users.filter((u, i) => users.findIndex((x) => x.name === u.name) === i)
}

export function summary(users: Online[]): string {
  const n = people(users).length
  return n === 1 ? '1 pessoa online' : `${n} pessoas online`
}

/** "ativo agora", "ativo há 5 min", "ativo há 2 h". */
export function activeFor(since: string, now: number): string {
  const min = Math.floor((now - new Date(since).getTime()) / 60000)
  if (min < 1) return 'ativo agora'
  return min < 60 ? `ativo há ${min} min` : `ativo há ${Math.floor(min / 60)} h`
}

/** Mesma pessoa, mesma cor (as cores são as dos blocos do painel). */
export function hue(name: string): string {
  let h = 0
  for (const c of name) h = (h * 31 + c.codePointAt(0)!) >>> 0
  return ['amber', 'teal', 'pink', 'lilac'][h % 4]
}

/** Espera antes de reconectar: 1 s, 2 s, 4 s… até 15 s. */
export const backoff = (tries: number) => Math.min(15000, 1000 * 2 ** tries)
