import { describe, expect, it } from 'vitest'
import { MAX_FAVS, MAX_RECENTS, pushRecent, toggleIn, validItem, type MediaItem } from './favorites'

const it1 = (n: number, kind: MediaItem['kind'] = 'img'): MediaItem => ({ kind, url: `https://x.test/${n}`, label: `#${n}` })

describe('favoritos', () => {
  it('liga e desliga', () => {
    const a = toggleIn([], it1(1))
    expect(a).toHaveLength(1)
    expect(toggleIn(a, it1(1))).toHaveLength(0)
  })
  it('limita a MAX_FAVS com o mais novo primeiro', () => {
    let l: MediaItem[] = []
    for (let i = 0; i < MAX_FAVS + 5; i++) l = toggleIn(l, it1(i))
    expect(l).toHaveLength(MAX_FAVS)
    expect(l[0].url).toBe(`https://x.test/${MAX_FAVS + 4}`)
  })
  it('recentes sem repetir e limitados', () => {
    let l: MediaItem[] = []
    for (let i = 0; i < 30; i++) l = pushRecent(l, it1(i % 26, 'sound'))
    expect(l).toHaveLength(MAX_RECENTS)
    expect(l[0].url).toBe('https://x.test/3')
    expect(new Set(l.map((x) => x.url)).size).toBe(l.length)
  })
  it('valida itens', () => {
    expect(validItem(it1(1))).toBe(true)
    expect(validItem({ kind: 'img', url: 'javascript:alert(1)', label: 'x' })).toBe(false)
    expect(validItem({ kind: 'video', url: 'https://a', label: 'x' })).toBe(false)
    expect(validItem(null)).toBe(false)
  })
})
