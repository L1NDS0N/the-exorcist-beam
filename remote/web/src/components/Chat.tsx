import { For, Show, createSignal, onCleanup, onSettled } from 'solid-js'
import { authApi, me, refreshMe, setMe } from '../lib/auth'
import { activeFor } from '../lib/chat'
import { onlineUsers, unread } from '../lib/live'
import { shown } from '../lib/profile'
import { clockSkew, now } from '../lib/store'
import { Avatar } from './Avatar'
import { Icon } from './Icon'

/** Topo do painel: só abre a página de Chats (com o total de não lidas). */
export function ChatButton(p: { onClick: () => void; active?: boolean }) {
  return (
    <button class="icon-btn top-btn" data-tip="Chats" data-testid="chat-button" aria-current={p.active ? 'page' : undefined}
      aria-label={`Abrir chats${unread() ? `, ${unread()} não lidas` : ''}`} onClick={() => p.onClick()}>
      <Icon name="chat" />
      <Show when={unread()}><span class="unread" data-testid="unread">{unread()}</span></Show>
    </button>
  )
}

/** Avatar do usuário: abre um menu com Perfil e Sair. */
export function UserMenu(p: { onProfile: () => void }) {
  const [open, setOpen] = createSignal(false)
  let root!: HTMLDivElement
  const away = (e: Event) => { if (!root.contains(e.target as Node)) setOpen(false) }
  const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false) }
  onSettled(() => { document.addEventListener('pointerdown', away); document.addEventListener('keydown', esc) })
  onCleanup(() => { document.removeEventListener('pointerdown', away); document.removeEventListener('keydown', esc) })
  const logout = async () => { await authApi.logout().catch(() => {}); setMe(null); refreshMe() }
  return (
    <div class="user-menu" ref={root}>
      <button class="top-btn avatar-btn" data-tip="Sua conta" data-testid="user-button" aria-haspopup="menu" aria-expanded={(open()) ? "true" : "false"}
        aria-label={`Conta de ${shown(me() ?? undefined)}`} onClick={() => setOpen(!open())}>
        <Avatar name={shown(me() ?? undefined, '?')} picture={me()?.picture} />
      </button>
      <Show when={open()}>
        <div class="popover" role="menu" data-testid="user-popover">
          <div class="pop-head">
            <Avatar name={shown(me() ?? undefined, '?')} picture={me()?.picture} />
            <span><b>{shown(me() ?? undefined)}</b><span class="hint">@{me()?.name} · {me()?.role === 'admin' ? 'administrador' : 'usuário'}</span></span>
          </div>
          <button role="menuitem" class="with-icon" onClick={() => { setOpen(false); p.onProfile() }}><Icon name="user" /> Perfil</button>
          <button role="menuitem" class="with-icon danger" onClick={logout}><Icon name="logout" /> Sair</button>
        </div>
      </Show>
    </div>
  )
}

/** Lista de quem está online, com aparelho e tempo. */
export function OnlineList(p: { onPick?: (name: string) => void }) {
  return (
    <ul class="online-list" data-testid="online-list" aria-label="Quem está online">
      <For each={onlineUsers()}>{(u) => (
        <li>
          <Avatar name={u.display || u.name} picture={u.picture} />
          <span>{u.display || u.name}{u.name === me()?.name ? ' (você)' : ''}</span>
          <span class="hint">{u.device === 'pc' ? 'PC' : 'celular'} · {activeFor(u.since, now() + clockSkew())}</span>
          <Show when={p.onPick && u.name !== me()?.name}>
            <button class="icon-btn small" data-tip={`Conversar com ${u.display || u.name}`} aria-label={`Conversar com ${u.name}`} onClick={() => p.onPick!(u.name)}><Icon name="chat" /></button>
          </Show>
        </li>
      )}</For>
    </ul>
  )
}
