import { describe, expect, it } from 'vitest'
import { mayBe, reachable, untilReveal } from './fuga'

describe('fuga pelo bairro', () => {
  it('alcance respeita prédios e borda', () => {
    const r = reachable(7, [[1, 0]], [0, 0], 2)
    expect(r.has('0,0')).toBe(true)
    expect(r.has('1,0')).toBe(false)
    expect(r.has('1,1')).toBe(true)
    expect(r.has('2,0')).toBe(false) // daria 2 passos só passando pelo prédio
    expect(reachable(7, [], [3, 3], 1).size).toBe(5)
  })
  it('onde o ladrão pode estar cresce a cada passo desde a última aparição', () => {
    const seen = { x: 3, y: 3, turn: 3 }
    expect([...mayBe(7, [], seen, 3)]).toEqual(['3,3'])
    expect(mayBe(7, [], seen, 4).size).toBe(5)
    expect(mayBe(7, [[3, 2]], seen, 4).has('3,2')).toBe(false)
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
