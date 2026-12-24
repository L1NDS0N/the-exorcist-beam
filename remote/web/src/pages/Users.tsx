import { For, Match, Show, Switch, createSignal } from 'solid-js'
import { me, signupApi, type Role } from '../lib/auth'
import { notify } from '../lib/store'
import { useSWR } from '../lib/swr'
import { canBlock, canDelete, methodLabel, shortAgent, usersApi, when, type AdminUser } from '../lib/users'
import { AsyncButton, Spinner } from '../components/AsyncButton'
import { Avatar } from '../components/Avatar'
import { CardHead } from '../components/CardHead'
import { Empty } from '../components/Empty'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { Sheet } from '../components/Sheet'
import { Skeleton } from '../components/Skeleton'
import { Tabs, useTab, type TabItem } from '../components/Tabs'

type Tab = 'users' | 'online' | 'history'

/** Usuários (só admin): contas, quem está online e histórico de acessos. */
export function Users() {
  const items = (): TabItem<Tab>[] => [['users', 'Usuários'], ['online', 'Online'], ['history', 'Acessos']]
  const [tab, go] = useTab<Tab>('hy300.usersTab', items)
  return (
    <Show when={me()?.role === 'admin'} fallback={<section class="card"><p class="muted">Só administradores.</p></section>}>
      <Tabs label="Seção de usuários" items={items()} value={tab()} onPick={go} />
      <Switch>
        <Match when={tab() === 'users'}><Accounts /></Match>
        <Match when={tab() === 'online'}><Online /></Match>
        <Match when={tab() === 'history'}><History /></Match>
      </Switch>
    </Show>
  )
}

const fail = (e: unknown) => notify((e as Error).message || 'Falhou')

function Accounts() {
  const list = useSWR('admin.users', usersApi.list)
  let nName!: HTMLInputElement, nPass!: HTMLInputElement, nRole!: HTMLSelectElement
  const [adding, setAdding] = createSignal(false)
  const [menu, setMenu] = createSignal<string | null>(null)
  const picked = () => list.data()?.find((u) => u.name === menu())
  const canDisconnect = (u: AdminUser) => u.sessions > 0 && u.name !== me()?.name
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
      setAdding(false)
    }, 'Usuário criado')
    setCreating(false)
  }
  return (
    <>
      <section class="card">
        <CardHead title="Contas" icon="users" info="O root (o administrador mais antigo) não pode ser excluído nem bloqueado. Bloquear derruba as sessões da pessoa e impede novos logins; desconectar só encerra as sessões abertas.">
          <button class="with-icon" onClick={() => setAdding(true)}><Icon name="plus" /> Novo usuário</button>
        </CardHead>
        <Show when={list.data()} fallback={<Skeleton n={3} testid="users-loading" />}>
          <div class="opts" data-testid="users-list">
            <For each={list.data()}>
              {(u) => (
                <div class="user-row" data-testid={`user-${u.name}`}>
                  <Avatar name={u.name} picture={u.picture} />
                  <span class="grow">
                    <strong>{u.name}</strong>
                    <span class="hint">{u.role === 'admin' ? 'admin' : 'usuário'}{u.root ? ' · root' : ''}{u.sessions ? ` · ${u.sessions === 1 ? '1 sessão' : `${u.sessions} sessões`}` : ''}</span>
                  </span>
                  <Show when={u.blocked}><span class="pill off">bloqueado</span></Show>
                  <Show when={canDisconnect(u) || canBlock(u, me()?.name) || canDelete(u, me()?.name)}>
                    <IconBtn icon="dots" tip={`Opções de ${u.name}`} onClick={() => setMenu(u.name)} />
                  </Show>
                </div>
              )}
            </For>
          </div>
        </Show>
      </section>
      <Show when={picked()}>{(u) => (
        <Sheet title={u().name} onClose={() => setMenu(null)}>
          <div class="opts">
            <Show when={canDisconnect(u())}>
              <AsyncButton tip="Encerrar as sessões abertas" run={() => act(() => usersApi.disconnect(u().name), 'Desconectado')}>Desconectar</AsyncButton>
            </Show>
            <Show when={canBlock(u(), me()?.name)}>
              <AsyncButton tip={u().blocked ? 'Permitir login de novo' : 'Impedir login e derrubar sessões'} testid={`block-${u().name}`}
                run={() => act(() => usersApi.block(u().name, !u().blocked), u().blocked ? 'Desbloqueado' : 'Bloqueado')}>
                {u().blocked ? 'Desbloquear' : 'Bloquear'}
              </AsyncButton>
            </Show>
            <Show when={canDelete(u(), me()?.name)}>
              <AsyncButton class="danger" testid={`delete-${u().name}`} run={() => remove(u())}>Excluir</AsyncButton>
            </Show>
          </div>
        </Sheet>
      )}</Show>
      <Show when={adding()}>
        <Sheet title="Novo usuário" onClose={() => setAdding(false)}>
          <form class="opts" onSubmit={create} data-testid="new-user">
            <label class="field">Nome
              <input ref={nName} aria-label="Nome do novo usuário" autocomplete="off" autofocus required />
            </label>
            <label class="field">Senha (mínimo 6 caracteres)
              <input ref={nPass} type="password" aria-label="Senha do novo usuário" autocomplete="new-password" minlength={6} required />
            </label>
            <label class="field">Papel
              <select ref={nRole} aria-label="Papel"><option value="user">Usuário</option><option value="admin">Administrador</option></select>
            </label>
            <p class="hint">Administradores veem esta tela e mudam configurações.</p>
            <button type="submit" class="primary with-icon" disabled={creating()} aria-busy={creating() ? 'true' : undefined}>
              {creating() ? <Spinner /> : null}Criar usuário
            </button>
          </form>
        </Sheet>
      </Show>
      <SelfSignup />
    </>
  )
}

/** Autocadastro (#69): liga/desliga e mostra os ultimos pedidos. */
function SelfSignup() {
  const st = useSWR('admin.signups', signupApi.log)
  const [saving, setSaving] = createSignal(false)
  const toggle = async (box: HTMLInputElement) => {
    const on = box.checked
    setSaving(true)
    try {
      await signupApi.enable(on)
      notify(on ? 'Autocadastro ligado' : 'Autocadastro desligado')
      await st.revalidate()
    } catch (e) { box.checked = !on; fail(e) } finally { setSaving(false) }
  }
  const result: Record<string, string> = { pedido: 'pediu', criada: 'conta criada', logado: 'aparelho logado', recusado: 'recusado no projetor', 'codigo-errado': 'código errado', limite: 'barrado (limite)' }
  return (
    <section class="card" data-testid="self-signup">
      <CardHead title="Autocadastro" icon="users" info="Quem está na sala cria a própria conta pelo app ou pelo painel. O projetor mostra um código de 6 dígitos e um QR por 2 minutos; a conta nova é sempre usuário comum. Para bloquear ou excluir, use a lista acima." />
      <Show when={st.data()} fallback={<Skeleton n={2} testid="users-loading" />}>
        <label class="switch">Aceitar contas novas
          <input type="checkbox" checked={st.data()!.enabled} disabled={saving()} onChange={(e) => toggle(e.currentTarget)} data-testid="self-signup-toggle" />
        </label>
        <div class="opts">
          <For each={[...st.data()!.log].reverse()} fallback={<Empty icon="users" text="Nenhum pedido ainda" />}>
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
        <CardHead title="Online agora" info="Quem está com o painel aberto neste momento.">
          <AsyncButton tip="Atualizar" class="icon-btn" run={() => Promise.all([online.revalidate(), sessions.revalidate()])}><Icon name="loader" /></AsyncButton>
        </CardHead>
        <Show when={online.data()} fallback={<Skeleton n={2} testid="users-loading" />}>
          <Show when={online.data()!.length} fallback={<Empty icon="users" text="Ninguém online" />}>
            <For each={online.data()}>
              {(o) => <div class="kv"><span>{o.name} <span class="muted">· {o.device}</span></span><span class="muted">desde {when(o.since)}</span></div>}
            </For>
          </Show>
        </Show>
      </section>
      <section class="card">
        <CardHead title="Sessões abertas" info="Cada navegador logado é uma sessão. Encerrar obriga a pessoa a entrar de novo naquele aparelho." />
        <Show when={sessions.data()} fallback={<Skeleton n={3} testid="users-loading" />}>
          <Show when={sessions.data()!.length} fallback={<Empty icon="lock" text="Nenhuma sessão aberta" />}>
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
      <Show when={hist.data()} fallback={<Skeleton n={5} testid="users-loading" />}>
        <Show when={rows().length} fallback={<Empty icon="clock" text={q() ? 'Nenhum acesso com esse nome' : 'Nenhum acesso ainda'} />}>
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
