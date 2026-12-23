import { describe, expect, it } from 'vitest'
import { captureError } from './capture'
import { level, refusal, talkFrame, toPcm16, TALK_OPUS } from './talk'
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
  it('separa sem permissão, sessão encerrada e projetor fora do ar', async () => {
    const ask = (status: number, body = {}) => (async () => new Response(JSON.stringify(body), { status })) as typeof fetch
    expect(await refusal(ask(200, { talk: false }))).toMatch(/permissão/)
    expect(await refusal(ask(401))).toMatch(/entre de novo/)
    expect(await refusal(ask(200, { talk: true }))).toMatch(/recusou/)
    expect(await refusal((async () => { throw new TypeError('rede') }) as typeof fetch)).toMatch(/fora do ar/)
  })
  it('explica cada falha do microfone', () => {
    const msg = (name: string) => captureError(new DOMException('', name), 'microfone')
    expect(msg('NotAllowedError')).toMatch(/permissão/)
    expect(msg('NotFoundError')).toMatch(/não tem microfone/)
    expect(msg('NotReadableError')).toMatch(/outro app/)
    expect(msg('TypeError')).toBe('Não deu para abrir o microfone')
  })
  it('segurar F fala no projetor', () => {
    expect(shortcutFor({ key: 'f' })).toEqual({ kind: 'ui', action: 'talk' })
  })
})
