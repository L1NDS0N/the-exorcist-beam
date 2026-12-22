import { afterEach, describe, expect, it, vi } from 'vitest'
import { canShareSheet, shareSheet } from './sharesheet'

const g = globalThis as Record<string, unknown>
afterEach(() => { delete g.ExorcistBeam; vi.unstubAllGlobals() })

describe('shareSheet', () => {
  it('sem navigator.share nem ponte: nao ha botao e nao finge compartilhar', async () => {
    vi.stubGlobal('navigator', {})
    expect(canShareSheet()).toBe(false)
    expect(await shareSheet({ url: 'https://x/sala/AB', title: 't', text: 'Entre' })).toBe(false)
  })
  it('no app usa a ponte nativa com texto + link', async () => {
    const calls: string[][] = []
    g.ExorcistBeam = { share: (t: string, p: string) => calls.push([t, p]) }
    vi.stubGlobal('navigator', {})
    expect(canShareSheet()).toBe(true)
    expect(await shareSheet({ url: 'https://x/sala/AB', title: 't', text: 'Entre' })).toBe(true)
    expect(calls).toEqual([['Entre https://x/sala/AB', '']])
  })
  it('no navegador abre navigator.share (nao copia)', async () => {
    const share = vi.fn(async () => {})
    vi.stubGlobal('navigator', { share })
    expect(await shareSheet({ url: 'https://x/sala/AB', title: 'Sala AB', text: 'Entre' })).toBe(true)
    expect(share).toHaveBeenCalledWith({ title: 'Sala AB', text: 'Entre', url: 'https://x/sala/AB' })
  })
})
