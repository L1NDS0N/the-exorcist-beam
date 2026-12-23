import { describe, expect, it } from 'vitest'
import { bubble } from './chat'
import { validItem } from './favorites'
import { OWN_MAX, OWN_SECONDS, fit, wavOf } from './ownmedia'

describe('mídia do aparelho', () => {
  it('encolhe pelo maior lado e não aumenta', () => {
    expect(fit(4000, 3000)).toEqual([512, 384])
    expect(fit(100, 50)).toEqual([100, 50])
    expect(fit(9000, 1)).toEqual([512, 1])
  })
  it('WAV no formato que o projetor confere, dentro do limite', async () => {
    const b = wavOf(new Float32Array(22050 * OWN_SECONDS).fill(2))
    expect(b.size).toBeLessThan(OWN_MAX)
    const v = new DataView(await b.arrayBuffer())
    expect(v.getUint32(40, true)).toBe(b.size - 44)
    expect(v.getUint32(28, true)).toBe(22050 * 2)
    expect(v.getInt16(44, true)).toBe(32767)
  })
  it('aparece no chat, mas nunca vira favorito', () => {
    expect(bubble({ kind: 'img', url: '/blob/ab', label: 'Foto' })).toEqual({ kind: 'img', url: '/blob/ab', alt: 'Foto' })
    expect(bubble({ kind: 'img', url: '/api/logout' }).kind).toBe('text')
    expect(validItem({ kind: 'img', url: '/blob/ab', label: 'x' })).toBe(false)
  })
})
