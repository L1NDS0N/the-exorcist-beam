import { describe, expect, it } from 'vitest'
import { barPages, pageAllowed, safePage, visibleAccountTabs, visibleConfigTabs, visiblePages } from './roles'

describe('menus por papel', () => {
  it('usuário comum não vê telas de gerência', () => {
    expect(visiblePages(false).map((p) => p.id)).toEqual(['home', 'mirror', 'games', 'config'])
    expect(visiblePages(true).map((p) => p.id)).toEqual(['home', 'mirror', 'monitor', 'apps', 'games', 'config', 'users'])
  })
  it('barra do celular tem no máximo 5 botões, contando o Mais', () => {
    const { bar, more } = barPages(visiblePages(true))
    expect(bar.map((p) => p.id)).toEqual(['home', 'mirror', 'apps', 'games'])
    expect(more.map((p) => p.id)).toEqual(['monitor', 'config', 'users'])
    expect(barPages(visiblePages(false))).toEqual({ bar: visiblePages(false), more: [] })
  })
  it('link para tela de admin volta ao Início', () => {
    for (const p of ['monitor', 'apps', 'users'] as const) {
      expect(pageAllowed(p, false)).toBe(false)
      expect(safePage(p, false)).toBe('home')
      expect(safePage(p, true)).toBe(p)
    }
    expect(safePage('chats', false)).toBe('chats')
    expect(safePage('profile', false)).toBe('profile')
  })
  it('Config sem abas de admin e sem abas vazias', () => {
    expect(visibleConfigTabs(false).map(([id]) => id)).toEqual(['remote', 'panel', 'account'])
    expect(visibleConfigTabs(true).map(([id]) => id)).toEqual(['remote', 'projector', 'panel', 'network', 'account', 'ai'])
    expect(visibleAccountTabs(false)).toHaveLength(1)
    expect(visibleAccountTabs(true).map(([id]) => id)).toEqual(['me', 'online', 'users'])
  })
})
