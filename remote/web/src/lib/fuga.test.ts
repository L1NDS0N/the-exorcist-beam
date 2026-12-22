import { describe, expect, it } from 'vitest'
import { reachable, untilReveal } from './fuga'

describe('fuga pelo bairro', () => {
  it('alcance respeita prédios e borda', () => {
    const r = reachable(7, [[1, 0]], [0, 0], 2)
    expect(r.has('0,0')).toBe(true)
    expect(r.has('1,0')).toBe(false)
    expect(r.has('1,1')).toBe(true)
    expect(r.has('2,0')).toBe(false) // daria 2 passos só passando pelo prédio
    expect(reachable(7, [], [3, 3], 1).size).toBe(5)
  })
  it('conta os turnos até a revelação', () => {
    expect(untilReveal(1, 3)).toBe(2)
    expect(untilReveal(3, 3)).toBe(3)
  })
})

describe('dicas da IA nos jogos novos', () => {
  it('detetive e fuga explicam as jogadas', async () => {
    const { moveHints } = await import('./aiplayer')
    expect(moveHints.detetive).toContain('"kill"')
    expect(moveHints.fuga).toContain('"move"')
  })
})
