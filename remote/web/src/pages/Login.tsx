import { For, Match, Show, Switch, createSignal, onSettled } from 'solid-js'
import { GoogleLogin } from '../components/GoogleLogin'
import { LoginApproval, pendingLogin, savePendingLogin } from '../components/LoginApproval'
import { authApi, entryOptions, googleOn, needsSetup, refreshMe, signupApi, signupOn, takePairSecret, takeSignupSecret, type DeviceAccount, type PairRef } from '../lib/auth'
import { Signup } from '../components/Signup'
import { PresenceStep } from '../components/PresenceStep'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'

type Step = 'start' | 'pair' | 'setup' | 'google' | 'approval' | 'signup'

/**
 * Tela de entrada em dois fatores: nome + senha (ou Google) e depois o QR/código do projetor,
 * que prova que a pessoa está na sala. Nunca lista contas, só as que já passaram pelo QR neste
 * aparelho, e essas pulam o QR (ainda pedem a senha).
 */
export function Login() {
  const secret = takePairSecret() // QR lido pela câmera do celular antes de digitar a conta
  const [ref, setRef] = createSignal<PairRef>(secret ? { secret } : {})
  const [asked, setAsked] = createSignal(secret ? null : pendingLogin())
  const [step, setStep] = createSignal<Step>(!secret && pendingLogin() ? 'approval' : 'start')
  const [err, setErr] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const [accounts, setAccounts] = createSignal<DeviceAccount[]>([])
  const [picked, setPicked] = createSignal<DeviceAccount | null>(null)
  const loadAccounts = () => authApi.deviceAccounts().then(setAccounts).catch(() => {})
  onSettled(() => { loadAccounts() })
  let creds = { name: '', password: '' }

  const run = async (fn: () => Promise<void>) => {
    setErr(''); setBusy(true)
    try { await fn() } catch (e) { setErr((e as Error).message) } finally { setBusy(false) }
  }

  // QR de autocadastro lido pela câmera do celular: confirma o pedido em andamento
  const signupSecret = takeSignupSecret()
  if (signupSecret) run(async () => { await signupApi.confirm({ secret: signupSecret }); await refreshMe() })

  const attempt = async (r: PairRef) => {
    const res = await authApi.login(creds.name, creds.password, r)
    if (res.kind === 'ok') return refreshMe()
    if (res.kind === 'approval') { savePendingLogin(res.id); setAsked(res.id); setStep('approval'); return }
    setRef({}); setStep('pair') // aparelho novo para esta conta: falta o QR
  }
  let lName!: HTMLInputElement, lPass!: HTMLInputElement
  const login = (e: Event) => {
    e.preventDefault()
    creds = { name: picked()?.name ?? lName.value.trim(), password: lPass.value }
    run(() => attempt(ref()))
  }
  const presence = async (r: PairRef) => {
    setErr('')
    try { await attempt(r) } catch (e) { setErr((e as Error).message) }
  }

  let setupName!: HTMLInputElement, setupPass!: HTMLInputElement, setupPass2!: HTMLInputElement
  const createAdmin = (e: Event) => {
    e.preventDefault()
    if (setupPass.value !== setupPass2.value) return setErr('As senhas não conferem')
    creds = { name: setupName.value.trim(), password: setupPass.value }
    run(() => attempt(ref()))
  }
  const forget = (a: DeviceAccount) => run(async () => {
    await authApi.forgetDevice(a.name)
    if (picked()?.name === a.name) setPicked(null)
    await loadAccounts()
  })

  return (
    <div class="login">
      <div class="card login-card">
        <Logo size={132} animated />
        <h1 class="brand-title">The Exorcist <span>Beam</span></h1>
        <p class="muted tagline">Expulsando o malware do seu projetor</p>
        <Switch>
          <Match when={step() === 'start' && needsSetup()}>
            <Show when={ref().secret || ref().code} fallback={
              <><p class="muted">Primeiro acesso: confirme pelo projetor para criar o administrador.</p>
                <PresenceStep onError={setErr} onRef={async (r) => { setRef(r); setStep('setup') }} /></>
            }>
              <SetupForm />
            </Show>
          </Match>
          <Match when={step() === 'setup'}>
            <SetupForm />
          </Match>
          <Match when={step() === 'start'}>
            <Show when={ref().secret}><p class="muted">QR do projetor lido. Agora entre com a sua conta.</p></Show>
            <Show when={accounts().length > 0}>
              <p class="muted" style={{ margin: 0 }}>Contas deste aparelho</p>
              <For each={entryOptions(accounts())}>
                {(o) => o.kind === 'account'
                  ? <div style={{ display: 'flex', gap: '6px' }}>
                      <button class={picked()?.name === o.account.name ? 'opt primary' : 'opt'} style={{ flex: 1 }} disabled={busy()} onClick={() => setPicked(o.account)}>
                        {o.account.display || o.account.name}
                      </button>
                      <button class="icon" data-tip="Esquecer neste aparelho" aria-label={`Esquecer ${o.account.name} neste aparelho`} disabled={busy()} onClick={() => forget(o.account)}><Icon name="close" /></button>
                    </div>
                  : <button class={picked() ? 'opt' : 'opt primary'} disabled={busy()} onClick={() => setPicked(null)}>Outra conta</button>}
              </For>
            </Show>
            <form class="opts" onSubmit={login}>
              <Show when={!picked()} fallback={<p style={{ margin: 0 }}>Senha de <b>{picked()!.display || picked()!.name}</b></p>}>
                <input ref={lName} placeholder="Nome da conta" aria-label="Nome da conta" autocomplete="username" required />
              </Show>
              <input ref={lPass} type="password" placeholder="Senha" aria-label="Senha" autocomplete="current-password" required />
              <button class="primary" type="submit" disabled={busy()}><Show when={busy()}><span class="spinner" aria-hidden="true" /></Show> Entrar</button>
            </form>
            <Show when={googleOn()}>
              <button class="google-btn" onClick={() => setStep('google')}><Icon name="google" /> Entrar com Google</button>
            </Show>
            <Show when={signupOn()}>
              <button onClick={() => setStep('signup')} style={{ padding: '10px' }} data-testid="signup-open">Criar minha conta</button>
            </Show>
            <p class="muted" style={{ 'font-size': '12px' }}>Num aparelho novo, depois da senha o projetor mostra um código para confirmar que você está na sala.</p>
          </Match>
          <Match when={step() === 'pair'}>
            <PresenceStep busy={busy()} onError={setErr} onRef={presence} />
            <button onClick={() => { setStep('start'); setErr('') }} style={{ padding: '10px' }}>Voltar</button>
          </Match>
          <Match when={step() === 'signup'}>
            <Signup onBack={() => setStep('start')} />
          </Match>
          <Match when={step() === 'google'}>
            <GoogleLogin onBack={() => setStep('start')} />
          </Match>
          <Match when={step() === 'approval' && asked()}>
            <LoginApproval id={asked()!} onEnd={(m) => { setErr(m ?? ''); setStep('start') }} />
          </Match>
        </Switch>
        <Show when={err() && step() !== 'signup'}><p class="danger" role="alert" style={{ margin: 0 }}>{err()}</p></Show>
      </div>
    </div>
  )

  function SetupForm() {
    return (
      <>
        <p>Crie a conta de administrador.</p>
        <form class="opts" onSubmit={createAdmin}>
          <input ref={setupName} placeholder="Seu nome" aria-label="Nome" autocomplete="username" required />
          <input ref={setupPass} type="password" placeholder="Senha (mín. 6)" aria-label="Senha" autocomplete="new-password" required />
          <input ref={setupPass2} type="password" placeholder="Repita a senha" aria-label="Repita a senha" autocomplete="new-password" required />
          <button class="primary" type="submit" disabled={busy()}>Criar e entrar</button>
        </form>
      </>
    )
  }
}
