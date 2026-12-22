import { For, Show, createSignal, onSettled } from 'solid-js'
import { CardHead } from './CardHead'
import { authApi, me, refreshMe, setMe, type DeviceInfo, type Role, type UserInfo } from '../lib/auth'
import { notify } from '../lib/store'
import { OnlineList } from './Chat'

const attempt = async (fn: () => Promise<void>, ok: string) => {
  try { await fn(); notify(ok) } catch (e) { notify((e as Error).message) }
}

/** Conta atual: trocar senha e sair. */
export function MyAccount() {
  let cur!: HTMLInputElement, nw!: HTMLInputElement
  return (
    <section class="card">
      <h2>Conta</h2>
      <div class="kv"><span>{me()?.name}</span><span class="muted">{me()?.role === 'admin' ? 'administrador' : 'usuário'}</span></div>
      <form class="opts" onSubmit={(e) => { e.preventDefault(); attempt(async () => { await authApi.changePassword(cur.value, nw.value); cur.value = nw.value = '' }, 'Senha alterada') }}>
        <input ref={cur} type="password" placeholder="Senha atual" aria-label="Senha atual" autocomplete="current-password" required />
        <input ref={nw} type="password" placeholder="Nova senha (mín. 6)" aria-label="Nova senha" autocomplete="new-password" required />
        <button type="submit">Trocar senha</button>
      </form>
      <Devices />
      <button class="danger" onClick={async () => { await authApi.logout().catch(() => {}); setMe(null); refreshMe() }}>Sair</button>
    </section>
  )
}

/** Aparelhos lembrados: o QR lido neles volta direto para esta conta. */
function Devices() {
  const [list, setList] = createSignal<DeviceInfo[]>([])
  const load = () => { authApi.devices().then(setList).catch(() => {}) }
  onSettled(() => load())
  return (
    <Show when={list().length}>
      <h3 style={{ margin: '8px 0 0', 'font-size': '14px' }}>Aparelhos lembrados</h3>
      <For each={list()}>
        {(d) => (
          <div class="kv">
            <span class="muted" style={{ 'font-size': '12px', overflow: 'hidden', 'text-overflow': 'ellipsis' }}>{d.agent || 'aparelho'} · {new Date(d.lastSeen).toLocaleDateString()}</span>
            <button class="danger" onClick={() => attempt(async () => { await authApi.revokeDevice(d.id); load() }, 'Aparelho esquecido')}>Esquecer</button>
          </div>
        )}
      </For>
    </Show>
  )
}

export function OnlineCard() {
  return (
    <section class="card">
      <h2>Online agora</h2>
      <OnlineList />
    </section>
  )
}

/** Quem pode entrar, e se pelo QR (só admin). */
export function UsersCard() {
  const [users, setUsers] = createSignal<UserInfo[]>([])
  const load = () => { authApi.users().then((u) => setUsers(u)).catch(() => {}) }
  onSettled(() => load())
  const act = async (fn: () => Promise<void>, ok: string) => { await attempt(fn, ok); load() }
  let nName!: HTMLInputElement, nPass!: HTMLInputElement, nRole!: HTMLSelectElement
  return (
    <section class="card">
      <CardHead title='Usuários' info='Com "QR" marcado, a pessoa entra sem senha escaneando o QR na tela do projetor. Administradores nunca entram pelo QR sem senha ou Google.' />
      <For each={users()}>
        {(u) => (
          <div class="kv">
            <span>{u.name} <span class="muted">· {u.role === 'admin' ? 'admin' : 'usuário'}</span></span>
            <span style={{ display: 'flex', gap: '8px', 'align-items': 'center' }}>
              <Show when={u.role !== 'admin'}><label class="muted" style={{ display: 'flex', gap: '6px', 'align-items': 'center', 'font-size': '12px' }}>
                QR <input type="checkbox" checked={u.qr} aria-label={`${u.name} pode entrar pelo QR`}
                  onChange={(e) => act(() => authApi.updateUser(u.name, u.role, e.currentTarget.checked), 'Atualizado')} />
              </label></Show>
              <Show when={u.name !== me()?.name}>
                <button class="danger" onClick={() => confirm(`Remover ${u.name}?`) && act(() => authApi.deleteUser(u.name), 'Removido')}>Remover</button>
              </Show>
            </span>
          </div>
        )}
      </For>
      <form class="opts" onSubmit={(e) => {
        e.preventDefault()
        act(async () => { await authApi.addUser({ name: nName.value.trim(), password: nPass.value, role: nRole.value as Role, qr: true }); nName.value = nPass.value = '' }, 'Usuário criado')
      }}>
        <input ref={nName} placeholder="Nome" aria-label="Nome do novo usuário" required />
        <input ref={nPass} type="password" placeholder="Senha (mín. 6)" aria-label="Senha do novo usuário" autocomplete="new-password" required />
        <select ref={nRole} aria-label="Papel"><option value="user">Usuário</option><option value="admin">Administrador</option></select>
        <button type="submit">Adicionar</button>
      </form>
    </section>
  )
}
