import { describe, expect, it } from 'vitest'
import type { GameDef } from './games'
import { blocker, initialValues, missing, phoneless, playersRange, problem, visible } from './setup'

const g: GameDef = {
  id: 'teste', name: 'Teste', about: '', min: 3, modes: ['own', 'shared'],
  options: [
    { key: 'theme', label: 'Tema', type: 'choice', default: '', choices: [{ value: '', label: 'Todos' }, { value: 'meu', label: 'Minhas' }] },
    { key: 'level', label: 'Nível', type: 'choice', default: '', source: 'levels', unless: { theme: ['meu'] } },
    { key: 'words', label: 'Palavras', type: 'text', default: '', when: { theme: ['meu'] } },
    { key: 'seconds', label: 'Tempo', type: 'choice', default: 45, advanced: true, choices: [{ value: 30, label: '30 s' }, { value: 45, label: '45 s' }] },
    { key: 'cats', label: 'Categorias', type: 'list', default: ['a'], min: 1, max: 2 },
  ],
}

describe('opções dos jogos (#104)', () => {
  it('começa com os padrões e aproveita o que o aparelho guardou, se ainda servir', () => {
    expect(initialValues(g, null)).toEqual({ theme: '', level: '', words: '', seconds: 45, cats: ['a'] })
    expect(initialValues(g, '{"seconds":30,"theme":"sumiu","cats":"x"}')).toMatchObject({ seconds: 30, theme: '', cats: ['a'] })
    expect(initialValues(g, 'lixo')).toMatchObject({ seconds: 45 })
  })
  it('mostra cada opção só quando faz sentido', () => {
    const [, level, words] = g.options!
    expect(visible(level, { theme: '' })).toBe(true)
    expect(visible(level, { theme: 'meu' })).toBe(false)
    expect(visible(words, { theme: 'meu' })).toBe(true)
    expect(visible(words, { theme: '' })).toBe(false)
  })
  it('acusa lista vazia ou cheia demais', () => {
    expect(problem(g, { cats: [] })).toMatch(/pelo menos 1/)
    expect(problem(g, { cats: ['a', 'b', 'c'] })).toMatch(/no máximo 2/)
    expect(problem(g, { cats: ['a'] })).toBe('')
  })
})

describe('jogadores e modos (#104)', () => {
  const ana = { id: 'p1' }, vo = { id: 'p2', manual: true }
  it('jogador sem celular conta no mínimo e a dica diz quantos faltam', () => {
    expect(missing(g, [ana])).toBe(2)
    expect(blocker(g, [ana])).toBe('Faltam 2 jogadores')
    expect(blocker(g, [ana, vo])).toBe('Falta 1 jogador')
    expect(blocker(g, [ana, vo, { id: 'p3' }])).toBe('')
  })
  it('jogo de segredos simultâneos não aceita quem está sem celular', () => {
    const own: GameDef = { ...g, min: 2, modes: ['own'] }
    expect(phoneless(own)).toBe(false)
    expect(blocker(own, [ana, vo])).toMatch(/próprio celular/)
    expect(phoneless(g)).toBe(true)
  })
  it('descreve a faixa de jogadores', () => {
    expect(playersRange({ min: 2 })).toBe('2 a 12 jogadores')
    expect(playersRange({ min: 4, max: 4 })).toBe('4 jogadores')
  })
})
