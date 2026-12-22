import { describe, expect, it } from 'vitest'
import { accel, createMouseSender, mirrorKey, wheelSteps } from './mouse'

describe('mouse', () => {
  it('acelera movimentos rapidos e mantem os lentos precisos', () => {
    const [slow] = accel(2, 0, 16)
    const [fast] = accel(60, 0, 16)
    expect(slow).toBeCloseTo(3.2)
    expect(fast / 60).toBeGreaterThan(slow / 2)
    expect(accel(1000, 0, 1)[0]).toBe(1000 * 1.6 * 4)
  })
  it('converte arraste em entalhes guardando o resto', () => {
    expect(wheelSteps(0, 90)).toEqual({ steps: -2, rest: 10 })
    expect(wheelSteps(10, -50)).toEqual({ steps: 1, rest: 0 })
  })
  it('mapeia teclas do espelho', () => {
    expect(mirrorKey({ key: 'a' })).toEqual({ text: 'a' })
    expect(mirrorKey({ key: 'Escape' })).toEqual({ key: 'back' })
    expect(mirrorKey({ key: 'Backspace' })).toEqual({ key: 'del' })
    expect(mirrorKey({ key: 'c', ctrlKey: true })).toBeNull()
    expect(mirrorKey({ key: 'F5' })).toBeNull()
  })
  it('junta movimentos enquanto um envio esta pendente', async () => {
    const sent: object[] = []
    let release!: () => void
    const s = createMouseSender((b) => { sent.push(b); return new Promise<void>((r) => (release = r)) })
    s.move(1, 1); s.move(2, 3); s.move(4, 0)
    expect(sent).toEqual([{ dx: 1, dy: 1, wheel: 0 }])
    release(); await Promise.resolve(); await Promise.resolve()
    expect(sent[1]).toEqual({ dx: 6, dy: 3, wheel: 0 })
  })
})
