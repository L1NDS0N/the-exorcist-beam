import { describe, expect, it } from 'vitest'
import { extractPalette, forBackground } from './palette'

const img = (fill: (i: number) => [number, number, number], n = 400) => {
  const d = new Uint8ClampedArray(n * 4)
  for (let i = 0; i < n; i++) { const [r, g, b] = fill(i); d.set([r, g, b, 255], i * 4) }
  return d
}

describe('extractPalette', () => {
  it('devolve null para imagem preta (DRM)', () => {
    expect(extractPalette(img(() => [0, 0, 0]))).toBeNull()
  })
  it('cor unica vira 3 copias da mesma cor', () => {
    const p = extractPalette(img(() => [240, 112, 58]))!
    expect(p).toHaveLength(3)
    expect(p[0]).toEqual([240, 112, 58])
  })
  it('separa duas cores bem diferentes, priorizando a mais saturada', () => {
    const p = extractPalette(img((i) => (i < 200 ? [200, 200, 200] : [10, 61, 220])))!
    expect(p[0]).toEqual([10, 61, 220])
    expect(p).toContainEqual([200, 200, 200])
  })
})

describe('forBackground', () => {
  it('escurece cores muito claras e mantem as escuras', () => {
    const [r, g, b] = forBackground([250, 250, 250])
    expect(0.2126 * r + 0.7152 * g + 0.0722 * b).toBeLessThanOrEqual(111)
    expect(forBackground([20, 30, 40])).toEqual([20, 30, 40])
  })
})
