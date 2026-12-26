import { Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { authApi, refreshMe } from '../lib/auth'
import { PresenceStep } from './PresenceStep'

type St = { status: string; message?: string; name?: string; picture?: string }

/** Login com Google pelo fluxo de dispositivo: codigo + google.com/device, depois confirmacao no projetor. */
export function GoogleLogin(p: { onBack: () => void }) {
  const [code, setCode] = createSignal<{ id: string; code: string; url: string } | null>(null)
  const [st, setSt] = createSignal<St>({ status: 'starting' })
  const [copied, setCopied] = createSignal(false)
  let timer: number | undefined
  let gone = false
  onCleanup(() => { gone = true; clearTimeout(timer) })

  // misses: falhas de rede seguidas. A pessoa sai para o site do Google e o Wi-Fi pode oscilar.
  const poll = async (id: string, misses = 0) => {
    try {
      const s = await authApi.googleStatus(id)
      if (gone) return
      setSt(s)
      if (s.status === 'ok') { await refreshMe(); return }
      if (['pending', 'approval', 'waiting'].includes(s.status)) timer = window.setTimeout(() => poll(id), 2000)
    } catch (e) {
      if (gone) return
      if (e instanceof TypeError && misses < 30) { timer = window.setTimeout(() => poll(id, misses + 1), 2000); return }
      setSt({ status: 'error', message: (e as Error).message })
    }
  }
  const start = async () => {
    clearTimeout(timer)
    setSt({ status: 'starting' })
    try {
      const c = await authApi.googleStart()
      setCode(c)
      setSt({ status: 'pending' })
      timer = window.setTimeout(() => poll(c.id), 2000)
    } catch (e) {
      setSt({ status: 'error', message: (e as Error).message })
    }
  }
  start()
  const copy = async () => {
    try { await navigator.clipboard.writeText(code()!.code); setCopied(true) } catch { /* sem area de transferencia (http) */ }
  }
  const done = () => !['starting', 'pending', 'approval', 'waiting', 'pair'].includes(st().status)
  const [perr, setPerr] = createSignal('')
  const pair = async (r: { secret?: string; code?: string }) => {
    setPerr('')
    try { await authApi.googlePair(code()!.id, r); setSt({ ...st(), status: 'ok' }); await refreshMe() } catch (e) { setPerr((e as Error).message) }
  }
  return (
    <div class="google-login" data-testid="google-login">
      <Switch>
        <Match when={st().status === 'starting'}><p class="muted">Pedindo um código ao Google…</p></Match>
        <Match when={st().status === 'pending' && code()}>
          <p>1. Abra <a href={code()!.url} target="_blank" rel="noreferrer"><b>{code()!.url.replace('https://', '')}</b></a></p>
          <p>2. Digite o código:</p>
          <button class="gcode" onClick={copy} data-tip="Copiar" data-testid="google-code">{code()!.code}</button>
          <Show when={copied()}><span class="muted" style={{ 'font-size': '12px' }}>Copiado</span></Show>
          <p class="muted" style={{ 'font-size': '13px' }}>3. Entre com sua conta Google e confirme. Aguardando…</p>
        </Match>
        <Match when={st().status === 'approval'}>
          <Show when={st().picture}><img class="gpic" src={st().picture} alt="" referrerpolicy="no-referrer" /></Show>
          <p><b>{st().name}</b>, confirme no projetor: escolha <b>Autorizar</b> na tela.</p>
        </Match>
        <Match when={st().status === 'waiting'}>
          <p>Ninguém respondeu no projetor. O pedido continua valendo: abra o The Exorcist Beam no projetor, aba Usuários.</p>
        </Match>
        <Match when={st().status === 'pair'}>
          <Show when={st().picture}><img class="gpic" src={st().picture} alt="" referrerpolicy="no-referrer" /></Show>
          <p><b>{st().name}</b>, falta só confirmar pelo projetor (aparelho novo).</p>
          <PresenceStep onError={setPerr} onRef={pair} />
          <Show when={perr()}><p class="danger" role="alert">{perr()}</p></Show>
        </Match>
        <Match when={st().status === 'ok'}><p>Entrando…</p></Match>
        <Match when={done()}><p class="error" data-testid="google-msg">{st().message || 'Não deu certo.'}</p></Match>
      </Switch>
      <div style={{ display: 'flex', gap: '8px', 'justify-content': 'center' }}>
        <Show when={done() && st().status !== 'ok' && st().status !== 'blocked'}><button data-tip="Pedir um novo código ao Google" onClick={start}>Tentar de novo</button></Show>
        <button onClick={p.onBack}>Voltar</button>
      </div>
    </div>
  )
}
