import { createSignal, getOwner, onCleanup } from 'solid-js'

/**
 * SWR (stale-while-revalidate), regra do painel: mostra na hora o que ja foi carregado
 * (memoria da sessao, ou localStorage com `persist`) e revalida em seguida.
 * `data() === undefined` so na primeira vez (skeleton). Se falhar sem dados, tenta de novo
 * sozinho com espera crescente (1s, 2s, 4s... ate 30s).
 */
const cache = new Map<string, unknown>()

/** Versao do formato salvo: mudar invalida tudo que estiver no localStorage. */
export const PERSIST_VERSION = 1
const PREFIX = `swr:v${PERSIST_VERSION}:`

type Store = Pick<Storage, 'getItem' | 'setItem'>
const storage = (): Store | null => {
  try { return typeof localStorage === 'undefined' ? null : localStorage } catch { return null }
}

export function readPersisted<T>(key: string, s: Store | null = storage()): T | undefined {
  if (!s) return undefined
  try {
    const raw = s.getItem(PREFIX + key)
    return raw == null ? undefined : (JSON.parse(raw) as { v: T }).v
  } catch { return undefined }
}

export function writePersisted(key: string, v: unknown, s: Store | null = storage()) {
  try { s?.setItem(PREFIX + key, JSON.stringify({ v, at: Date.now() })) } catch { /* cheio ou bloqueado */ }
}

/** Espera antes da tentativa n (0, 1, 2...): 1s, 2s, 4s... ate 30s. */
export const backoff = (n: number) => Math.min(30_000, 1000 * 2 ** n)

export interface SWROptions {
  /** Guarda no localStorage (para listas lentas e que mudam pouco). */
  persist?: boolean
}

export function useSWR<T>(key: string, fetcher: () => Promise<T>, opts: SWROptions = {}) {
  let initial = cache.get(key) as T | undefined
  if (initial === undefined && opts.persist) {
    initial = readPersisted<T>(key)
    if (initial !== undefined) cache.set(key, initial)
  }
  // embrulhado em objeto: no Solid 2, createSignal(funcao) vira sinal derivado
  const [box, setBox] = createSignal<{ v: T | undefined }>({ v: initial })
  const data = () => box().v
  const store = (v: T) => {
    cache.set(key, v)
    if (opts.persist) writePersisted(key, v)
    setBox({ v })
  }
  const [error, setError] = createSignal<Error | null>(null)
  const [loading, setLoading] = createSignal(false)
  let tries = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let alive = true
  const revalidate = async () => {
    clearTimeout(timer)
    setLoading(true)
    try {
      const v = await fetcher()
      tries = 0
      store(v)
      setError(null)
    } catch (e) {
      setError(e as Error)
      if (alive && data() === undefined) timer = setTimeout(revalidate, backoff(tries++))
    } finally {
      setLoading(false)
    }
  }
  if (getOwner()) onCleanup(() => { alive = false; clearTimeout(timer) })
  revalidate()
  return { data, error, loading, revalidate, mutate: (v: T) => store(v) }
}
