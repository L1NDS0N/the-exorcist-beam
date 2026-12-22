import { createSignal } from 'solid-js'

/**
 * SWR (stale-while-revalidate), regra do painel: mostra na hora o que ja foi carregado
 * (memoria da sessao) e revalida em seguida. `data() === undefined` so na primeira vez (skeleton).
 */
const cache = new Map<string, unknown>()

export function useSWR<T>(key: string, fetcher: () => Promise<T>) {
  // embrulhado em objeto: no Solid 2, createSignal(funcao) vira sinal derivado
  const [box, setBox] = createSignal<{ v: T | undefined }>({ v: cache.get(key) as T | undefined })
  const data = () => box().v
  const setData = (f: () => T) => setBox({ v: f() })
  const [error, setError] = createSignal<Error | null>(null)
  const [loading, setLoading] = createSignal(false)
  const revalidate = async () => {
    setLoading(true)
    try {
      const v = await fetcher()
      cache.set(key, v)
      setData(() => v)
      setError(null)
    } catch (e) {
      setError(e as Error)
    } finally {
      setLoading(false)
    }
  }
  revalidate()
  return { data, error, loading, revalidate, mutate: (v: T) => { cache.set(key, v); setData(() => v) } }
}
