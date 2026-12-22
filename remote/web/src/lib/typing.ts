import { api } from './api'
import type { RemoteKey } from './keymap'

export type TypeOp = { t: 'text'; s: string } | { t: 'del'; n: number } | { t: 'key'; k: RemoteKey }

/**
 * Diferenca entre o valor anterior e o atual do campo (por code point, para acentos e emojis).
 * Usa o prefixo comum: apaga o que sobrou do anterior e digita o resto do atual.
 */
export function diffInput(prev: string, cur: string): TypeOp[] {
  const a = Array.from(prev), b = Array.from(cur)
  let i = 0
  while (i < a.length && i < b.length && a[i] === b[i]) i++
  const ops: TypeOp[] = []
  if (a.length > i) ops.push({ t: 'del', n: a.length - i })
  if (b.length > i) ops.push({ t: 'text', s: b.slice(i).join('') })
  return ops
}

/** Junta operacoes vizinhas do mesmo tipo (rajadas rapidas). */
export function coalesce(ops: TypeOp[]): TypeOp[] {
  const out: TypeOp[] = []
  for (const op of ops) {
    const last = out[out.length - 1]
    if (last?.t === 'text' && op.t === 'text') last.s += op.s
    else if (last?.t === 'del' && op.t === 'del') last.n += op.n
    else out.push({ ...op })
  }
  return out
}

/** Fila em ordem: uma requisicao por vez; o que chega enquanto isso e juntado. */
export function createTypingQueue(send: (op: TypeOp) => Promise<unknown> = sendOp, onError: () => void = () => {}) {
  let pending: TypeOp[] = []
  let running = false
  const pump = async () => {
    if (running) return
    running = true
    try {
      while (pending.length) {
        const batch = coalesce(pending)
        pending = []
        for (const op of batch) {
          try { await send(op) } catch { onError() }
        }
      }
    } finally { running = false }
  }
  return {
    push(...ops: TypeOp[]) { pending.push(...ops); return pump() },
    idle: () => !running && !pending.length,
  }
}

async function sendOp(op: TypeOp) {
  if (op.t === 'text') return api.text(op.s)
  if (op.t === 'key') return api.key(op.k)
  for (let i = 0; i < op.n; i++) await api.key('del')
}
