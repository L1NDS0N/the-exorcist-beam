import { describe, expect, it } from 'vitest'
import { level, talkFrame, toPcm16, TALK_OPUS } from './talk'
import { shortcutFor } from './keymap'

describe('falar no projetor', () => {
  it('monta o quadro [tipo][seq][ms][dados] em big-endian', () => {
    const b = talkFrame(TALK_OPUS, 0x10203, 0x1_0000_0005, new Uint8Array([9, 8]))
    expect(Array.from(b)).toEqual([1, 0x02, 0x03, 0, 0, 0, 5, 9, 8])
  })
  it('converte para PCM 16 bits little-endian com corte', () => {
    expect(Array.from(toPcm16(new Float32Array([0, 1, -2])))).toEqual([0, 0, 0xff, 0x7f, 0x01, 0x80])
  })
  it('nivel: silencio 0, sinal forte satura em 1', () => {
    expect(level(new Float32Array(480))).toBe(0)
    expect(level(new Float32Array(480).fill(0.5))).toBe(1)
  })
  it('segurar F fala no projetor', () => {
    expect(shortcutFor({ key: 'f' })).toEqual({ kind: 'ui', action: 'talk' })
  })
})
