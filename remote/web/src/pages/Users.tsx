import { For, Match, Show, Switch, createSignal } from 'solid-js'
import { me, signupApi, type Role } from '../lib/auth'
import { api } from '../lib/api'
import { notify } from '../lib/store'
import { useSWR } from '../lib/swr'
import { canBlock, canDelete, methodLabel, shortAgent, usersApi, when, type AdminUser } from '../lib/users'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'

type Tab = 'users' | 'online' | 'history'

/** Usuários (só admin): contas, quem está online e histórico de acessos. */
export function Users() {
  const [tab, setTab] = createSignal<Tab>((localStorage.getItem('hy300.usersTab') as Tab) || 'users')
  const go = (t: Tab) => { setTab(t); localStorage.setItem('hy300.usersTab', t) }
  const b = (t: Tab, label: string) => (
    <button aria-pressed={String(tab() === t) as 'true' | 'false'} onClick={() => go(t)}>{label}</button>
  )
  return (
    <Show when={me()?.role === 'admin'} fallback={<section class="card"><p class="muted">Só administradores.</p></section>}>
      <div class="seg" style={{ 'grid-template-columns': 'repeat(3, 1fr)' }} role="group" aria-label="Seção de usuários">
        {b('users', 'Usuários')}
        {b('online', 'Online')}
        {b('history', 'Acessos')}
      </div>
      <Switch>
        <Match when={tab() === 'users'}><Accounts /></Match>
        <Match when={tab() === 'online'}><Online /></Match>
        <Match when={tab() === 'history'}><History /></Match>
      </Switch>
    </Show>
  )
}

function Skeleton(p: { n: number }) {
  return (
    <div class="opts skeleton" aria-busy="true" aria-label="Carregando" data-testid="users-loading">
      <For each={Array.from({ length: p.n }, (_, i) => i)}>{() => <span class="sk sk-line" style={{ height: '18px' }} />}</For>
    </div>
  )
}

const fail = (e: unknown) => notify((e as Error).message || 'Falhou')

function Accounts() {
  const list = useSWR('admin.users', usersApi.list)
  let nName!: HTMLInputElement, nPass!: HTMLInputElement, nRole!: HTMLSelectElement
  const [creating, setCreating] = createSignal(false)
  const act = async (f: () => Promise<unknown>, ok: string) => {
    try { await f(); notify(ok); await list.revalidate() } catch (e) { fail(e) }
  }
  const remove = (u: AdminUser) => {
    if (!confirm(`Excluir a conta "${u.name}"? Isso não pode ser desfeito.`)) return
    return act(() => usersApi.remove(u.name), 'Usuário excluído')
  }
  const create = async (e: SubmitEvent) => {
    e.preventDefault()
    if (creating()) return
    setCreating(true)
    await act(async () => {
      await usersApi.create({ name: nName.value.trim(), password: nPass.value, role: nRole.value as Role })
      nName.value = nPass.value = ''
    }, 'Usuário criado')
    setCreating(false)
  }
  return (
    <>
      <section class="card">
        <CardHead title="Contas" icon="users" info="O root (o administrador mais antigo) não pode ser excluído nem bloqueado. Bloquear derruba as sessões da pessoa e impede novos logins; desconectar só encerra as sessões abertas." />
        <Show when={list.data()} fallback={<Skeleton n={3} />}>
          <div class="opts" data-testid="users-list">
            <For each={list.data()}>
              {(u) => (
                <div class="kv" style={{ 'align-items': 'center', 'flex-wrap': 'wrap' }} data-testid={`user-${u.name}`}>
                  <span>
                    <strong>{u.name}</strong>{' '}
                    <span class="muted">· {u.role === 'admin' ? 'admin' : 'usuário'}{u.root ? ' · root' : ''}{u.sessions ? ` · ${u.sessions} sessão(ões)` : ''}</span>
                    <Show when={u.blocked}> <span class="pill off">bloqueado</span></Show>
                  </span>
                  <span class="app-btns">
                    <Show when={u.sessions > 0 && u.name !== me()?.name}>
                      <AsyncButton tip="Encerrar as sessões abertas" run={() => act(() => usersApi.disconnect(u.name), 'Desconectado')}>Desconectar</AsyncButton>
                    </Show>
                    <Show when={canBlock(u, me()?.name)}>
                      <AsyncButton tip={u.blocked ? 'Permitir login de novo' : 'Impedir login e derrubar sessões'} testid={`block-${u.name}`}
                        run={() => act(() => usersApi.block(u.name, !u.blocked), u.blocked ? 'Desbloqueado' : 'Bloqueado')}>
                        {u.blocked ? 'Desbloquear' : 'Bloquear'}
                      </AsyncButton>
                    </Show>
                    <Show when={canDelete(u, me()?.name)}>
                      <AsyncButton class="danger" testid={`delete-${u.name}`} run={() => remove(u)}>Excluir</AsyncButton>
                    </Show>
                  </span>
                </div>
              )}
            </For>
          </div>
        </Show>
      </section>
      <section class="card">
        <CardHead title="Novo usuário" info="Senha com no mínimo 6 caracteres. Administradores veem esta tela e mudam configurações." />
        <form onSubmit={create} data-testid="new-user">
          <input ref={nName} placeholder="Nome" aria-label="Nome do novo usuário" autocomplete="off" required />
          <input ref={nPass} type="password" placeholder="Senha (mín. 6)" aria-label="Senha do novo usuário" autocomplete="new-password" minlength={6} required />
          <select ref={nRole} aria-label="Papel"><option value="user">Usuário</option><option value="admin">Administrador</option></select>
          <button type="submit" class="with-icon" disabled={creating()} aria-busy={creating() ? 'true' : undefined} style={{ padding: '10px' }}>
            {creating() ? <span class="spinner" aria-hidden="true" /> : null}Criar usuário
          </button>
        </form>
      </section>
      <SelfSignup />
    </>
  )
}

/** Autocadastro (#69): liga/desliga e mostra os ultimos pedidos. */
function SelfSignup() {
  const st = useSWR('admin.signups', signupApi.log)
  const toggle = async () => {
    try {
      const v = await api.settings()
      await api.saveSettings({ ...v, server: { ...v.server!, selfSignup: !st.data()?.enabled } })
      notify(st.data()?.enabled ? 'Autocadastro desligado' : 'Autocadastro ligado')
      await st.revalidate()
    } catch (e) { fail(e) }
  }
  const result: Record<string, string> = { pedido: 'pediu', criada: 'conta criada', logado: 'aparelho logado', recusado: 'recusado no projetor', 'codigo-errado': 'código errado', limite: 'barrado (limite)' }
  return (
    <section class="card" data-testid="self-signup">
      <CardHead title="Autocadastro" icon="users" info="Quem está na sala cria a própria conta pelo app ou pelo painel. O projetor mostra um código de 6 dígitos e um QR por 2 minutos; a conta nova é sempre usuário comum. Para bloquear ou excluir, use a lista acima." />
      <Show when={st.data()} fallback={<Skeleton n={2} />}>
        <div class="kv" style={{ 'align-items': 'center' }}>
          <span>{st.data()!.enabled ? 'Ligado' : 'Desligado'}</span>
          <AsyncButton testid="self-signup-toggle" run={toggle}>{st.data()!.enabled ? 'Desligar' : 'Ligar'}</AsyncButton>
        </div>
        <div class="opts">
          <For each={[...st.data()!.log].reverse()} fallback={<p class="muted">Nenhum pedido ainda.</p>}>
            {(e) => <div class="kv"><span><strong>{e.name || '?'}</strong> <span class="muted">· {e.mode} · {e.ip}</span></span><span class="muted">{result[e.result] ?? e.result} · {when(e.at)}</span></div>}
          </For>
        </div>
      </Show>
    </section>
  )
}

function Online() {
  const online = useSWR('admin.online', usersApi.online)
  const sessions = useSWR('admin.sessions', usersApi.sessions)
  const revoke = async (id: string) => {
    try { await usersApi.revoke(id); notify('Sessão encerrada'); await sessions.revalidate() } catch (e) { fail(e) }
  }
  return (
    <>
      <section class="card">
        <div style={{ display: 'flex', 'justify-content': 'space-between', 'align-items': 'start' }}>
          <CardHead title="Online agora" info="Quem está com o painel aberto neste momento." />
          <AsyncButton tip="Atualizar" class="ghost" run={() => Promise.all([online.revalidate(), sessions.revalidate()])}><Icon name="loader" /></AsyncButton>
        </div>
        <Show when={online.data()} fallback={<Skeleton n={2} />}>
          <Show when={online.data()!.length} fallback={<p class="muted">Ninguém online.</p>}>
            <For each={online.data()}>
              {(o) => <div class="kv"><span>{o.name} <span class="muted">· {o.device}</span></span><span class="muted">desde {when(o.since)}</span></div>}
            </For>
          </Show>
        </Show>
      </section>
      <section class="card">
        <CardHead title="Sessões abertas" info="Cada navegador logado é uma sessão. Encerrar obriga a pessoa a entrar de novo naquele aparelho." />
        <Show when={sessions.data()} fallback={<Skeleton n={3} />}>
          <Show when={sessions.data()!.length} fallback={<p class="muted">Nenhuma sessão.</p>}>
            <div class="opts" data-testid="sessions-list">
              <For each={sessions.data()}>
                {(s) => (
                  <div class="kv" style={{ 'align-items': 'center' }}>
                    <span>{s.user} <span class="muted">· {shortAgent(s.agent)} · visto {when(s.lastSeen)}</span></span>
                    <AsyncButton tip="Encerrar esta sessão" class="danger" run={() => revoke(s.id)}><Icon name="close" /></AsyncButton>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </Show>
      </section>
    </>
  )
}

function History() {
  const hist = useSWR('admin.history', usersApi.history)
  const [q, setQ] = createSignal('')
  const rows = () => (hist.data() ?? []).filter((h) => !q() || h.user.toLowerCase().includes(q().toLowerCase()))
  return (
    <section class="card">
      <CardHead title="Histórico de acessos" info="Os últimos 100 logins (senha, QR ou Google), do mais recente para o mais antigo." />
      <input type="search" placeholder="Filtrar por usuário" aria-label="Filtrar por usuário" value={q()} onInput={(e) => setQ(e.currentTarget.value)} />
      <Show when={hist.data()} fallback={<Skeleton n={5} />}>
        <Show when={rows().length} fallback={<p class="muted">Nenhum acesso.</p>}>
          <div class="opts" data-testid="history-list">
            <For each={rows()}>
              {(h) => (
                <div class="kv"><span>{h.user} <span class="muted">· {methodLabel(h.method)} · {shortAgent(h.agent)}</span></span><span class="muted">{when(h.time)}</span></div>
              )}
            </For>
          </div>
        </Show>
      </Show>
    </section>
  )
}
