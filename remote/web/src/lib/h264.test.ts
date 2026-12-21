import { describe, expect, it } from 'vitest'
import { AnnexBReader, codecFromSps } from './h264'

const nal = (...b: number[]) => [0, 0, 0, 1, ...b]

describe('AnnexBReader', () => {
  it('junta SPS+PPS ao quadro-chave e separa quadros seguintes', () => {
    const r = new AnnexBReader()
    const stream = new Uint8Array([...nal(0x67, 0x42, 0xc0, 0x1f), ...nal(0x68, 1), ...nal(0x65, 9, 9), ...nal(0x41, 7), ...nal(0x41, 8)])
    const frames = r.push(stream)
    expect(frames).toHaveLength(2) // o ultimo fica no buffer ate chegar o proximo start code
    expect(frames[0].key).toBe(true)
    expect([...frames[0].data]).toEqual([...nal(0x67, 0x42, 0xc0, 0x1f), ...nal(0x68, 1), ...nal(0x65, 9, 9)])
    expect(frames[1].key).toBe(false)
    expect(codecFromSps(r.sps!)).toBe('avc1.42c01f')
  })

  it('aguenta start code partido entre pedacos', () => {
    const r = new AnnexBReader()
    const all = [...nal(0x65, 1, 2, 3), ...nal(0x41, 4), ...nal(0x41, 5)]
    const got = []
    for (const b of all) got.push(...r.push(new Uint8Array([b])))
    expect(got).toHaveLength(2)
    expect([...got[0].data]).toEqual(nal(0x65, 1, 2, 3))
    expect([...got[1].data]).toEqual(nal(0x41, 4))
  })

  it("flush entrega o ultimo quadro quando o fluxo para", () => {
    const r = new AnnexBReader()
    expect(r.push(new Uint8Array([...nal(0x67, 0x42, 0xc0, 0x1f), ...nal(0x65, 1, 2)]))).toHaveLength(0)
    const f = r.flush()
    expect(f).toHaveLength(1)
    expect(f[0].key).toBe(true)
  })
})
