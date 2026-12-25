import { flush } from 'solid-js'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { onPlay, playBridge, setBuying, setLicense, shouldAsk, type License } from './license'

const free: License = { enabled: true, supporter: false, days: 3, snoozed: false }

describe('shouldAsk', () => {
  it('uma vez por dia, a partir do segundo dia de uso', () => {
    expect(shouldAsk(free, null, 'hoje')).toBe(true)
    expect(shouldAsk(free, 'ontem', 'hoje')).toBe(true)
    expect(shouldAsk(free, 'hoje', 'hoje')).toBe(false)
    expect(shouldAsk({ ...free, days: 0 }, null, 'hoje')).toBe(false)
  })
  it('nunca para quem apoiou, adiou ou não tem loja', () => {
    expect(shouldAsk({ ...free, supporter: true }, null, 'hoje')).toBe(false)
    expect(shouldAsk({ ...free, snoozed: true }, null, 'hoje')).toBe(false)
    expect(shouldAsk({ ...free, enabled: false }, null, 'hoje')).toBe(false)
    expect(shouldAsk(null, null, 'hoje')).toBe(false)
  })
})

describe('compra vinda do app', () => {
  const g = globalThis as Record<string, unknown>
  const done = vi.fn()
  const purchase = { data: '{"a":1}', signature: 'x', confirmed: false }
  beforeEach(() => {
    done.mockReset()
    g.BeamPlay = { check: vi.fn(), buy: vi.fn(), done }
    setLicense(free)
    setBuying(false)
    flush()
  })
  afterEach(() => { delete g.BeamPlay; vi.unstubAllGlobals() })
  const answer = (status: number, body: unknown) => {
    const f = vi.fn(async (_url: string, _init?: RequestInit) => new Response(typeof body === 'string' ? body : JSON.stringify(body), { status }))
    vi.stubGlobal('fetch', f)
    return f
  }

  it('só confirma no Google depois que o projetor guardou', async () => {
    const f = answer(200, { ...free, supporter: true })
    await onPlay({ purchase })
    expect(f).toHaveBeenCalledOnce()
    expect(JSON.parse(String(f.mock.calls[0][1]?.body))).toEqual({ data: '{"a":1}', signature: 'x' })
    expect(done).toHaveBeenCalledWith('{"a":1}')
  })
  it('não confirma quando o projetor recusa', async () => {
    answer(400, 'o Google Play não confirmou esta compra')
    await onPlay({ purchase })
    expect(done).not.toHaveBeenCalled()
  })
  it('compra já guardada e confirmada não repete o pedido', async () => {
    const f = answer(200, free)
    setLicense({ ...free, supporter: true })
    flush()
    await onPlay({ purchase: { ...purchase, confirmed: true } })
    expect(f).not.toHaveBeenCalled()
  })
  it('a versão do GitHub não tem a ponte', () => {
    delete g.BeamPlay
    expect(playBridge()).toBeUndefined()
  })
})
