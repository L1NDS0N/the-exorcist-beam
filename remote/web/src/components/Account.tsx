import { For, Show, createSignal, onSettled } from 'solid-js'
import { CardHead } from './CardHead'
import { authApi, me, refreshMe, setMe, type Role, type UserInfo } from '../lib/auth'
import { notify } from '../lib/store'
import { OnlineList } from './Chat'

/** Conta atual (sair, trocar senha) e, para admin, gerencia de usuarios. */
export function Account() {
  const [users, setUsers] = createSignal<UserInfo[]>([])
  const load = () => { if (me()?.role === 'admin') authApi.users().then((u) => setUsers(u)).catch(() => {}) }
  onSettled(() => load())
  const act = async (fn: () => Promise<void>, ok: string) => {
    try { await fn(); notify(ok); load() } catch (e) { notify((e as Error).message) }
  }

  let cur!: HTMLInputElement, nw!: HTMLInputElement
  let nName!: HTMLInputElement, nPass!: HTMLInputElement, nRole!: HTMLSelectElement

  return (
    <>
      <section class="card">
        <h2>Conta</h2>
        <div class="kv"><span>{me()?.name}</span><span class="muted">{me()?.role === 'admin' ? 'administrador' : 'usuário'}</span></div>
        <form class="opts" onSubmit={(e) => { e.preventDefault(); act(async () => { await authApi.changePassword(cur.value, nw.value); cur.value = nw.value = '' }, 'Senha alterada') }}>
          <input ref={cur} type="password" placeholder="Senha atual" aria-label="Senha atual" autocomplete="current-password" required />
          <input ref={nw} type="password" placeholder="Nova senha (mín. 6)" aria-label="Nova senha" autocomplete="new-password" required />
          <button data-tip="Salvar a nova senha" type="submit" style={{ padding: '10px' }}>Trocar senha</button>
        </form>
        <button data-tip="Sair" class="danger" style={{ padding: '10px' }} onClick={async () => { await authApi.logout().catch(() => {}); setMe(null); refreshMe() }}>Sair</button>
      </section>
      <section class="card">
        <h2>Online agora</h2>
        <OnlineList />
      </section>
      <Show when={me()?.role === 'admin'}>
        <section class="card">
          <CardHead title='Usuários' info='Com "QR" marcado, a pessoa entra sem senha escaneando o QR na tela do projetor.' />
          <For each={users()}>
            {(u) => (
              <div class="kv" style={{ 'align-items': 'center' }}>
                <span>{u.name} <span class="muted">· {u.role === 'admin' ? 'admin' : 'usuário'}</span></span>
                <span style={{ display: 'flex', gap: '8px', 'align-items': 'center' }}>
                  <label class="muted" style={{ 'font-size': '12px' }}>
                    QR <input type="checkbox" checked={u.qr} aria-label={`${u.name} pode entrar pelo QR`}
                      onChange={(e) => act(() => authApi.updateUser(u.name, u.role, e.currentTarget.checked), 'Atualizado')} />
                  </label>
                  <Show when={u.name !== me()?.name}>
                    <button data-tip="Remover" class="danger" style={{ background: 'none', padding: '4px' }}
                      onClick={() => confirm(`Remover ${u.name}?`) && act(() => authApi.deleteUser(u.name), 'Removido')}>Remover</button>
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
            <button data-tip="Criar o usuário" type="submit" style={{ padding: '10px' }}>Adicionar</button>
          </form>
        </section>
      </Show>
    </>
  )
}
