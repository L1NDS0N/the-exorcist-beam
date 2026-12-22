/** Regras do chat e da presença (sem rede nem tela). O projetor guarda só um histórico curto na memória. */
export type Online = { name: string; device: 'celular' | 'pc'; picture?: string; display?: string; since: string }
/** to = destinatário de um chat privado (vazio = global); sid = id do servidor (evita duplicar o histórico). */
export type Msg = { id: number; sid?: number; kind: 'chat' | 'reaction' | 'error'; from: string; to?: string; text: string; at: string }
export type Stored = { id: number; from: string; to?: string; text: string; at: string }
export type ChatEvent = { type: 'chat' | 'reaction' | 'error'; id?: number; from?: string; to?: string; text: string; at: string }
export type WsEvent =
  | { type: 'presence'; users?: Online[]; at: string }
  | { type: 'history'; msgs?: Stored[]; at: string }
  | ChatEvent

export const reactions = [
  { text: '👍', label: 'Curtir' },
  { text: '😂', label: 'Rir' },
  { text: '⏸️', label: 'Pausa aí' },
] as const

/** Só as últimas ficam na memória da aba; fechou o painel, acabou. */
export const KEEP = 300
let seq = 0

export function append(list: Msg[], e: ChatEvent): Msg[] {
  if (e.id && list.some((m) => m.sid === e.id)) return list
  return [...list, { id: ++seq, sid: e.id, kind: e.type, from: e.from ?? '', to: e.to || undefined, text: e.text, at: e.at }].slice(-KEEP)
}

/** Junta o histórico que o projetor manda ao conectar (sem repetir o que a aba já tem). */
export function mergeHistory(list: Msg[], msgs: Stored[] = []): Msg[] {
  const have = new Set(list.map((m) => m.sid).filter(Boolean))
  const old: Msg[] = msgs.filter((m) => !have.has(m.id)).map((m) => ({ id: ++seq, sid: m.id, kind: 'chat', from: m.from, to: m.to || undefined, text: m.text, at: m.at }))
  return [...old, ...list].sort((a, b) => a.at.localeCompare(b.at) || a.id - b.id).slice(-KEEP)
}

/** Conversa de uma mensagem para quem vê: "" = global; senão, o nome da outra pessoa. */
export function convOf(m: Pick<Msg, 'from' | 'to'>, myName: string): string {
  if (!m.to) return ''
  return m.from === myName ? m.to : m.from
}

export type Conv = { id: string; last?: Msg; unread: number }

/** Lista de conversas: o global primeiro, depois os privados pela mais recente. */
export function conversations(list: Msg[], myName: string, unread: Record<string, number>, extra: string[] = []): Conv[] {
  const last = new Map<string, Msg>()
  for (const m of list) if (m.kind !== 'error') last.set(convOf(m, myName), m)
  for (const x of extra) if (x && x !== myName && !last.has(x)) last.set(x, undefined as unknown as Msg)
  const dms = [...last.keys()].filter((k) => k !== '')
    .sort((a, b) => (last.get(b)?.at ?? '').localeCompare(last.get(a)?.at ?? '') || a.localeCompare(b))
  return ['', ...dms].map((id) => ({ id, last: last.get(id), unread: unread[id] ?? 0 }))
}

/** Total de não lidas (badge do botão de chat). */
export const totalUnread = (u: Record<string, number>) => Object.values(u).reduce((a, b) => a + b, 0)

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
