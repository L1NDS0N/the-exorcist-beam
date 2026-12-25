import type { IconName } from './icons'

/** Quem vê cada tela. 'admin' some por completo para o usuário comum (nem aparece desabilitada). */
export type Page = 'home' | 'mirror' | 'monitor' | 'apps' | 'games' | 'config' | 'users' | 'chats' | 'profile'
export type PageDef = { id: Page; label: string; icon: IconName; admin?: boolean; /** No celular, vai para "Mais" quando não cabem todas. */ more?: boolean }

export const pages: PageDef[] = [
  { id: 'home', label: 'Início', icon: 'home' },
  { id: 'mirror', label: 'Espelho', icon: 'cast' },
  { id: 'monitor', label: 'Monitor', icon: 'activity', admin: true, more: true },
  { id: 'apps', label: 'Apps', icon: 'apps', admin: true },
  { id: 'games', label: 'Jogos', icon: 'dice' },
  { id: 'config', label: 'Config', icon: 'settings', more: true },
  { id: 'users', label: 'Usuários', icon: 'users', admin: true, more: true },
]

/** Telas fora do menu (chat, perfil) são de todos. */
const adminPages = new Set<Page>(pages.filter((p) => p.admin).map((p) => p.id))

export const visiblePages = (admin: boolean) => pages.filter((p) => admin || !p.admin)
/** Barra de baixo do celular: até 5 botões. Passou disso, as telas menos usadas vão para "Mais". */
export const barPages = (list: PageDef[]): { bar: PageDef[]; more: PageDef[] } =>
  list.length <= 5 ? { bar: list, more: [] } : { bar: list.filter((p) => !p.more), more: list.filter((p) => p.more) }
export const pageAllowed = (id: Page, admin: boolean) => admin || !adminPages.has(id)
/** Tela pedida por link ou estado antigo: sem permissão, volta ao Início. */
export const safePage = (id: Page, admin: boolean): Page => (pageAllowed(id, admin) ? id : 'home')

export type ConfigTab = 'remote' | 'projector' | 'panel' | 'network' | 'account' | 'ai'
const configTabs: [ConfigTab, string, boolean?][] = [
  ['remote', 'Controle'], ['projector', 'Projetor', true], ['panel', 'Painel'], ['network', 'Rede', true], ['account', 'Conta'], ['ai', 'IA', true],
]
/** O que há em cada seção, para a lista da Config no celular. */
export const configInfo: Record<ConfigTab, { icon: IconName; about: string }> = {
  remote: { icon: 'gamepad', about: 'Atalhos do controle' },
  projector: { icon: 'cast', about: 'Proteção, telemetria, voz, som e logs' },
  panel: { icon: 'phone', about: 'Prévia, aparência, app e notificações' },
  network: { icon: 'wifi', about: 'Endereço seguro' },
  account: { icon: 'user', about: 'Sua conta e quem está online' },
  ai: { icon: 'sparkles', about: 'Modelo e chave do assistente' },
}
export const visibleConfigTabs = (admin: boolean): [ConfigTab, string][] =>
  configTabs.filter(([, , a]) => admin || !a).map(([id, label]) => [id, label])

export type AccountTab = 'me' | 'online' | 'users'
export const visibleAccountTabs = (admin: boolean): [AccountTab, string][] =>
  admin ? [['me', 'Minha conta'], ['online', 'Online'], ['users', 'Usuários']] : [['me', 'Minha conta']]
