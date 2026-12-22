import { api } from './api'
import type { Range, Sample } from './telemetry'

/** Histórico de telemetria no IndexedDB: fica só neste navegador; o projetor apaga o que já entregou. */
const DB = 'exorcist-telemetria'

const done = <T>(r: IDBRequest<T>) => new Promise<T>((ok, no) => { r.onsuccess = () => ok(r.result); r.onerror = () => no(r.error) })
const finished = (t: IDBTransaction) => new Promise<void>((ok, no) => { t.oncomplete = () => ok(); t.onerror = t.onabort = () => no(t.error) })

let conn: Promise<IDBDatabase> | null = null
function open(): Promise<IDBDatabase> {
  conn ??= (() => {
    const r = indexedDB.open(DB, 1)
    r.onupgradeneeded = () => {
      r.result.createObjectStore('samples', { keyPath: 't' }) // mesma hora = mesma amostra: repetir não duplica
      r.result.createObjectStore('meta')
    }
    return done(r)
  })()
  conn.catch(() => { conn = null }) // ex.: janela anônima sem armazenamento; tenta de novo depois
  return conn
}

/** Guarda as amostras e, na mesma transação, até onde este navegador já recebeu. */
export async function save(l: Sample[], cursor?: number) {
  const t = (await open()).transaction(['samples', 'meta'], 'readwrite')
  const st = t.objectStore('samples')
  for (const s of l) st.put(s)
  if (cursor !== undefined) t.objectStore('meta').put(cursor, 'cursor')
  await finished(t)
}

export async function read(r?: Range): Promise<Sample[]> {
  const st = (await open()).transaction('samples').objectStore('samples')
  return done(st.getAll(r ? IDBKeyRange.bound(r.from, r.to) : null))
}

export async function count(): Promise<number> {
  return done((await open()).transaction('samples').objectStore('samples').count())
}

export async function clear() {
  const t = (await open()).transaction('samples', 'readwrite')
  t.objectStore('samples').clear()
  await finished(t)
}

async function meta<T>(key: string): Promise<T | undefined> {
  return done((await open()).transaction('meta').objectStore('meta').get(key))
}

async function clientId(): Promise<string> {
  const old = await meta<string>('client')
  if (old) return old
  const id = Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, '0')).join('')
  const t = (await open()).transaction('meta', 'readwrite')
  t.objectStore('meta').put(id, 'client')
  await finished(t)
  return id
}

const KNOWN: Record<string, string> = { 'io.hy300.painel': 'The Exorcist Beam', 'com.android.tv.settings': 'Configurações', 'com.android.settings': 'Configurações' }
/** Nomes dos apps: os do projetor, guardados aqui para valer também sem rede. */
export async function appNames(): Promise<Record<string, string>> {
  const old = (await meta<Record<string, string>>('names')) ?? KNOWN
  const list = await api.apps().catch(() => [])
  if (!list.length) return old
  const names = { ...old, ...Object.fromEntries(list.map((a) => [a.package, a.label])) }
  const t = (await open()).transaction('meta', 'readwrite')
  t.objectStore('meta').put(names, 'names')
  await finished(t)
  return names
}

let running: Promise<number> | null = null
/** Baixa o lote pendente, guarda e só então confirma (aí o projetor apaga). Devolve quantas chegaram. */
export function sync(): Promise<number> {
  running ??= (async () => {
    const client = await clientId()
    const b = await api.telemetry(client, (await meta<number>('cursor')) ?? 0)
    if (b.samples.length) {
      await save(b.samples, b.cursor)
      navigator.storage?.persist?.().catch(() => {}) // pede para o navegador não descartar o histórico
    }
    // confirma sempre: se a confirmação anterior se perdeu, o projetor ainda está segurando o lote
    if (b.cursor) await api.telemetryAck(client, b.cursor)
    return b.samples.length
  })().finally(() => { running = null })
  return running
}

/** Busca o lote ao abrir o painel e quando ele volta para a frente (no máximo a cada 5 min). */
export function startTelemetry(): () => void {
  let last = 0
  const go = () => {
    if (document.visibilityState !== 'visible' || Date.now() - last < 300_000) return
    last = Date.now()
    sync().catch(() => {}) // sem rede ou sem armazenamento: o lote espera no projetor
  }
  go()
  document.addEventListener('visibilitychange', go)
  return () => document.removeEventListener('visibilitychange', go)
}
