import { describe, expect, it } from 'vitest'
import type { GameDef, PartyState } from './games'
import { championText, currentGame, leadText, medal, nextBlocker, progress, standings } from './party'

const players = [{ id: 'a', name: 'Ana' }, { id: 'b', name: 'Bia' }, { id: 'c', name: 'Caio' }]
const party = (points: Record<string, number>, more: Partial<PartyState> = {}): PartyState => ({
  games: [{ id: 'quiz', name: 'Quiz' }, { id: 'velha', name: 'Velha' }], at: 0,
  table: Object.entries(points).map(([id, p]) => ({ id, points: p })), ...more,
})

describe('Noite de Jogos', () => {
  it('ordena por pontos e empatados dividem o lugar', () => {
    expect(standings(party({ a: 1, b: 4, c: 4 }), players).map((r) => [r.name, r.place])).toEqual([['Bia', 1], ['Caio', 1], ['Ana', 3]])
    expect(standings(party({ a: 1, x: 9 }), players)).toEqual([{ id: 'a', name: 'Ana', points: 1, gain: 0, place: 1 }])
    expect([1, 3, 4].map((place) => medal({ place, points: 1 }))).toEqual(['🥇', '🥉', '4º'])
    expect(medal({ place: 1, points: 0 })).toBe('–')
  })
  it('diz quem lidera e quem venceu', () => {
    const rows = (p: Record<string, number>) => standings(party(p), players)
    expect(leadText(rows({ a: 0, b: 0 }))).toBe('')
    expect(leadText(rows({ a: 3, b: 0 }))).toBe('Ana lidera')
    expect(leadText(rows({ a: 3, b: 3 }))).toBe('Ana e Bia lideram')
    expect(championText(rows({ a: 1, b: 3 }))).toBe('Campeão da noite: Bia')
    expect(championText(rows({ a: 3, b: 3 }))).toBe('Empate na noite: Ana e Bia')
    expect(championText(rows({ a: 3, b: 3, c: 3 }))).toBe('Empate de 3 na noite')
    expect(leadText(rows({ a: 3, b: 3, c: 3 }))).toBe('3 empatados na frente')
    expect(championText(rows({ a: 0 }))).toBe('Ninguém pontuou nesta noite')
  })
  it('mostra o jogo da vez e o motivo de não poder começar', () => {
    const games = [{ id: 'quiz', name: 'Quiz', about: '', min: 4 }] as GameDef[]
    expect(currentGame(party({}))?.name).toBe('Quiz')
    expect(progress(party({}, { at: 1 }))).toBe('Jogo 2 de 2')
    expect(nextBlocker(party({}), games, players)).toBe('Falta 1 jogador')
    expect(nextBlocker(party({}), [{ ...games[0], min: 2 }], players)).toBe('')
    expect(currentGame(party({}, { at: 2, done: true }))).toBeUndefined()
    expect(progress(party({}, { at: 2, done: true }))).toBe('Jogo 2 de 2')
  })
})
