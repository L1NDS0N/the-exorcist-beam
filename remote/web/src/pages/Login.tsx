import { For, Match, Show, Switch, createSignal } from 'solid-js'
import { authApi, needsSetup, refreshMe, takePairSecret, type PairRef, type UserInfo } from '../lib/auth'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'

type Step = 'start' | 'waiting' | 'choose' | 'setup' | 'password'

/** Tela de entrada: QR na tela do projetor (padrao), codigo de 6 digitos ou senha. */
export function Login() {
  const secret = takePairSecret()
  const [step, setStep] = createSignal<Step>('start')
  const [err, setErr] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const [users, setUsers] = createSignal<UserInfo[]>([])
  let ref: PairRef = {}

  const run = async (fn: () => Promise<void>) => {
    setErr(''); setBusy(true)
    try { await fn() } catch (e) { setErr((e as Error).message) } finally { setBusy(false) }
  }

  const useRef = (p: PairRef) => run(async () => {
    const r = await authApi.pairUsers(p)
    ref = p
    setUsers(r.users)
    setStep(r.setup ? 'setup' : 'choose')
  })
  if (secret) useRef({ secret })

  const showQR = () => run(async () => { await authApi.pairStart(); setStep('waiting') })
  const claim = (name: string) => run(async () => { await authApi.pairClaim(ref, name); await refreshMe() })

  let setupName!: HTMLInputElement, setupPass!: HTMLInputElement, setupPass2!: HTMLInputElement
  const createAdmin = (e: Event) => {
    e.preventDefault()
    if (setupPass.value !== setupPass2.value) return setErr('As senhas não conferem')
    run(async () => { await authApi.pairClaim(ref, setupName.value.trim(), setupPass.value); await refreshMe() })
  }
  let lName!: HTMLInputElement, lPass!: HTMLInputElement
  const login = (e: Event) => {
    e.preventDefault()
    run(async () => { await authApi.login(lName.value.trim(), lPass.value); await refreshMe() })
  }

  return (
    <div class="login">
      <div class="card login-card">
        <Logo size={132} animated />
        <h1 class="brand-title">The Exorcist <span>Beam</span></h1>
        <p class="muted tagline">Expulsando o malware do seu projetor</p>
        <Switch>
          <Match when={step() === 'start'}>
            <p class="muted">{needsSetup() ? 'Primeiro acesso: o QR vai aparecer no projetor para criar o administrador.' : 'Entre pelo QR na tela do projetor.'}</p>
            <button class="primary" disabled={busy()} onClick={showQR}><Icon name="cast" /> Mostrar QR no projetor</button>
            <Show when={!needsSetup()}>
              <button onClick={() => setStep('password')} style={{ padding: '10px' }}>Entrar com senha</button>
            </Show>
          </Match>
          <Match when={step() === 'waiting'}>
            <p>Escaneie o QR que apareceu no projetor com a câmera do celular.</p>
            <p class="muted" style={{ 'font-size': '13px' }}>No PC, digite o código mostrado abaixo do QR:</p>
            <input class="code" inputmode="numeric" maxlength={6} autofocus placeholder="000000" aria-label="Código do projetor"
              onInput={(e) => { const v = e.currentTarget.value.replace(/\D/g, ''); e.currentTarget.value = v; if (v.length === 6) useRef({ code: v }) }} />
            <button onClick={showQR} disabled={busy()} style={{ padding: '10px' }}>Mostrar de novo</button>
          </Match>
          <Match when={step() === 'choose'}>
            <p>Entrar como:</p>
            <For each={users()} fallback={<p class="muted">Nenhuma conta permite entrar pelo QR. Use a senha.</p>}>
              {(u) => <button class="opt" onClick={() => claim(u.name)}>{u.name}<span class="muted" style={{ 'margin-left': 'auto', 'font-size': '12px' }}>{u.role === 'admin' ? 'administrador' : ''}</span></button>}
            </For>
            <button onClick={() => setStep('password')} style={{ padding: '10px' }}>Entrar com senha</button>
          </Match>
          <Match when={step() === 'setup'}>
            <p>Crie a conta de administrador.</p>
            <form class="opts" onSubmit={createAdmin}>
              <input ref={setupName} placeholder="Seu nome" aria-label="Nome" autocomplete="username" required />
              <input ref={setupPass} type="password" placeholder="Senha (mín. 6)" aria-label="Senha" autocomplete="new-password" required />
              <input ref={setupPass2} type="password" placeholder="Repita a senha" aria-label="Repita a senha" autocomplete="new-password" required />
              <button class="primary" type="submit" disabled={busy()}>Criar e entrar</button>
            </form>
          </Match>
          <Match when={step() === 'password'}>
            <form class="opts" onSubmit={login}>
              <input ref={lName} placeholder="Nome" aria-label="Nome" autocomplete="username" required />
              <input ref={lPass} type="password" placeholder="Senha" aria-label="Senha" autocomplete="current-password" required />
              <button class="primary" type="submit" disabled={busy()}>Entrar</button>
            </form>
            <button onClick={() => setStep('start')} style={{ padding: '10px' }}>Usar QR</button>
          </Match>
        </Switch>
        <Show when={err()}><p class="danger" role="alert" style={{ margin: 0 }}>{err()}</p></Show>
      </div>
    </div>
  )
}
