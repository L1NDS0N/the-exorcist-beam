import { afterEach, describe, expect, it } from 'vitest'
import { canScanQr, pairRefFrom, scanWithApp } from './qrscan'

describe('pairRefFrom', () => {
  it('le o link do QR do projetor', () => {
    expect(pairRefFrom('https://192.168.0.10:8300/#pair=Ab_c-12')).toEqual({ secret: 'Ab_c-12' })
    expect(pairRefFrom('http://x/#pair=zz')).toEqual({ secret: 'zz' })
  })
  it('aceita so o codigo de 6 digitos', () => {
    expect(pairRefFrom(' 123456 ')).toEqual({ code: '123456' })
    expect(pairRefFrom('http://x/?code=654321')).toEqual({ code: '654321' })
  })
  it('recusa outros QRs', () => {
    expect(pairRefFrom('https://x/#signup=abc')).toBeNull()
    expect(pairRefFrom('1234567')).toBeNull()
    expect(pairRefFrom('wifi:abc 123456 xyz')).toBeNull()
  })
})

describe('ponte do app', () => {
  const g = globalThis as Record<string, unknown>
  afterEach(() => { delete g.BeamApp; delete g.onBeamQr })
  it('usa window.BeamApp.scanQr e devolve em onBeamQr', () => {
    let called = 0
    g.BeamApp = { scanQr: () => { called++ } }
    const got: string[] = []
    expect(canScanQr()).toBe(true)
    expect(scanWithApp((t) => got.push(t))).toBe(true)
    expect(called).toBe(1)
    ;(g.onBeamQr as (t: string) => void)('http://x/#pair=s1')
    expect(got).toEqual(['http://x/#pair=s1'])
  })
  it('sem ponte nao abre', () => { expect(scanWithApp(() => {})).toBe(false) })
})
