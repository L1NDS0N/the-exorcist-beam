import { describe, expect, it } from 'vitest'
import { dicebear, photoError, randomSeeds, shown } from './profile'
import { emojis, findEmojis, notoUrl } from './emoji'

describe('perfil', () => {
  it('valida a URL da foto como o servidor', () => {
    expect(photoError('')).toBeNull()
    expect(photoError('https://x.com/a.gif')).toBeNull()
    expect(photoError('https://x.com/a.webp?x=1')).toBeNull()
    expect(photoError('http://x.com/a.png')).toMatch(/https/)
    expect(photoError('javascript:alert(1)')).toMatch(/https/)
    expect(photoError('https://u:p@x.com/a.png')).toBe('Endereço inválido')
    expect(photoError('nada')).toBe('Endereço inválido')
  })
  it('DiceBear sem chave e seeds aleatórias', () => {
    expect(dicebear('bottts', 'a b')).toBe('https://api.dicebear.com/9.x/bottts/svg?seed=a%20b')
    let i = 0
    expect(randomSeeds(3, () => [0.1, 0.2, 0.3][i++])).toHaveLength(3)
  })
  it('Noto Animated Emoji: URL, sequências sem fe0f e busca sem acento', () => {
    expect(notoUrl('1f600')).toBe('https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/512.webp')
    expect(notoUrl('1F44B_1F3FD')).toBe('https://fonts.gstatic.com/s/e/notoemoji/latest/1f44b_1f3fd/512.webp')
    expect(notoUrl('2764_fe0f_200d_1f525')).toBe('https://fonts.gstatic.com/s/e/notoemoji/latest/2764_200d_1f525/512.webp')
    expect(emojis.length).toBeGreaterThan(150)
    expect(new Set(emojis.map((e) => e.cp)).size).toBe(emojis.length)
    expect(findEmojis('FANTASMA').map((e) => e.cp)).toContain('1f47b')
    expect(findEmojis('coração').length).toBeGreaterThan(3)
    expect(findEmojis('', 'Animais').every((e) => e.cat === 'Animais')).toBe(true)
  })
  it('nome exibido', () => {
    expect(shown({ name: 'ana', display: 'Ana Clara' })).toBe('Ana Clara')
    expect(shown({ name: 'ana' })).toBe('ana')
  })
})

import { notoStill, stillOf } from './emoji'
import { findMemes, memeText, memeUrl } from './memes'
describe('webp sob demanda (#60/#62)', () => {
  it('prévia parada', () => {
    expect(notoStill('1f600')).toBe('https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/128.png')
    expect(stillOf('https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/512.webp')).toBe('https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/128.png')
    expect(stillOf('https://api.memegen.link/images/bongo/a/b.webp')).toBe('https://api.memegen.link/images/bongo/a/b.jpg')
    expect(stillOf('https://x.com/a.webp')).toBeNull()
  })
  it('memegen', () => {
    expect(memeText('oi tudo? 50%')).toBe('oi_tudo~q_50~p')
    expect(memeUrl('buzz', 'a b', '')).toBe('https://api.memegen.link/images/buzz/a_b/_.webp')
    expect(memeUrl('bongo', '', '', 128)).toBe('https://api.memegen.link/images/bongo.webp?width=128')
    expect(findMemes([{ id: 'doge', name: 'Doge', animated: false, keywords: [] }], 'DOG')).toHaveLength(1)
  })
})
