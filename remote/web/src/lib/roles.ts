import type { IconName } from './icons'

/** Quem vê cada tela. 'admin' some por completo para o usuário comum (nem aparece desabilitada). */
export type Page = 'home' | 'mirror' | 'monitor' | 'apps' | 'games' | 'config' | 'users' | 'chats' | 'profile'
export type PageDef = { id: Page; label: string; icon: IconName; admin?: boolean }

export const pages: PageDef[] = [
  { id: 'home', label: 'Início', icon: 'home' },
  { id: 'mirror', label: 'Espelho', icon: 'cast' },
  { id: 'monitor', label: 'Monitor', icon: 'activity', admin: true },
  { id: 'apps', label: 'Apps', icon: 'apps', admin: true },
  { id: 'games', label: 'Jogos', icon: 'dice' },
  { id: 'config', label: 'Config', icon: 'settings' },
  { id: 'users', label: 'Usuários', icon: 'users', admin: true },
]

/** Telas fora do menu (chat, perfil) são de todos. */
const adminPages = new Set<Page>(pages.filter((p) => p.admin).map((p) => p.id))

export const visiblePages = (admin: boolean) => pages.filter((p) => admin || !p.admin)
export const pageAllowed = (id: Page, admin: boolean) => admin || !adminPages.has(id)
/** Tela pedida por link ou estado antigo: sem permissão, volta ao Início. */
export const safePage = (id: Page, admin: boolean): Page => (pageAllowed(id, admin) ? id : 'home')

export type ConfigTab = 'remote' | 'projector' | 'panel' | 'network' | 'account' | 'ai'
const configTabs: [ConfigTab, string, boolean?][] = [
  ['remote', 'Controle'], ['projector', 'Projetor', true], ['panel', 'Painel'], ['network', 'Rede', true], ['account', 'Conta'], ['ai', 'IA', true],
]
export const visibleConfigTabs = (admin: boolean): [ConfigTab, string][] =>
  configTabs.filter(([, , a]) => admin || !a).map(([id, label]) => [id, label])

export type AccountTab = 'me' | 'online' | 'users'
export const visibleAccountTabs = (admin: boolean): [AccountTab, string][] =>
  admin ? [['me', 'Minha conta'], ['online', 'Online'], ['users', 'Usuários']] : [['me', 'Minha conta']]
