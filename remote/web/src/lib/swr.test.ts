import { afterEach, describe, expect, it, vi } from 'vitest'
import { backoff, readPersisted, useSWR, writePersisted, PERSIST_VERSION } from './swr'

const mem = () => {
  const m = new Map<string, string>()
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), m }
}

describe('swr persist', () => {
  it('grava e le com chave versionada', () => {
    const s = mem()
    writePersisted('apps', [{ package: 'a' }], s)
    expect([...s.m.keys()]).toEqual([`swr:v${PERSIST_VERSION}:apps`])
    expect(readPersisted('apps', s)).toEqual([{ package: 'a' }])
    expect(readPersisted('outra', s)).toBeUndefined()
  })
  it('ignora lixo e storage ausente', () => {
    const s = mem()
    s.setItem(`swr:v${PERSIST_VERSION}:x`, '{quebrado')
    expect(readPersisted('x', s)).toBeUndefined()
    expect(readPersisted('x', null)).toBeUndefined()
    expect(() => writePersisted('x', 1, { getItem: () => null, setItem: () => { throw new Error('cheio') } })).not.toThrow()
  })
})

describe('swr retry', () => {
  afterEach(() => vi.useRealTimers())
  it('backoff 1s, 2s, 4s... ate 30s', () => {
    expect([0, 1, 2, 3, 4, 5, 9].map(backoff)).toEqual([1000, 2000, 4000, 8000, 16000, 30000, 30000])
  })
  it('tenta de novo sozinho quando falha sem dados', async () => {
    vi.useFakeTimers()
    let n = 0
    const f = vi.fn(async () => { if (++n < 3) throw new Error('fora'); return 'ok' })
    const r = useSWR('retry-test', f)
    await vi.advanceTimersByTimeAsync(0)
    expect(r.error()).toBeTruthy()
    expect(r.data()).toBeUndefined()
    await vi.advanceTimersByTimeAsync(1000)
    expect(f).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(2000)
    expect(f).toHaveBeenCalledTimes(3)
    expect(r.data()).toBe('ok')
    await vi.advanceTimersByTimeAsync(60_000)
    expect(f).toHaveBeenCalledTimes(3)
  })
})
