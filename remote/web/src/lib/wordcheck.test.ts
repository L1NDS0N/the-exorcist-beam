import { describe, expect, it } from 'vitest'
import { foldWord } from './wordcheck'
import { gameLook } from './games'

describe('clássicos adaptados (#108)', () => {
  it('compara sem acento nem maiúsculas', () => {
    expect(foldWord('  Maçã-Verde ')).toBe('maca verde')
    expect(foldWord('ÔNIBUS')).toBe('onibus')
  })
  it('cada jogo novo tem cara própria e dica para a IA', async () => {
    const { moveHints } = await import('./aiplayer')
    for (const id of ['batata', 'costas', 'stopimg', 'domino']) {
      expect(gameLook[id].emoji).toBeTruthy()
      expect(moveHints[id]).toBeTruthy()
    }
  })
})
