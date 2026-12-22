import { For, Match, Show, Switch, createSignal } from 'solid-js'
import { GoogleLogin } from '../components/GoogleLogin'
import { LoginApproval, pendingLogin, savePendingLogin } from '../components/LoginApproval'
import { authApi, googleOn, pairOptions, needsSetup, refreshMe, signupApi, signupOn, takePairSecret, takeSignupSecret, type PairRef, type UserInfo } from '../lib/auth'
import { Signup } from '../components/Signup'
import { QrScanButton } from '../components/QrScanButton'
import { pairRefFrom } from '../lib/qrscan'
import { Icon } from '../components/Icon'
import { Logo } from '../components/Logo'

type Step = 'pairpass' | 'google' | 'approval' | 'start' | 'waiting' | 'choose' | 'setup' | 'password' | 'signup' | 'device'

/** Tela de entrada: QR na tela do projetor (padrao), codigo de 6 digitos ou senha. */
export function Login() {
  const secret = takePairSecret()
  const [asked, setAsked] = createSignal(secret ? null : pendingLogin())
  const [step, setStep] = createSignal<Step>(secret || !pendingLogin() ? 'start' : 'approval')
  const [err, setErr] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const [users, setUsers] = createSignal<UserInfo[]>([])
  const [device, setDevice] = createSignal<UserInfo | null>(null)
  const opts = () => pairOptions({ device: device(), users: users(), google: googleOn(), signup: signupOn() })
  let ref: PairRef = {}

  const run = async (fn: () => Promise<void>) => {
    setErr(''); setBusy(true)
    try { await fn() } catch (e) { setErr((e as Error).message) } finally { setBusy(false) }
  }

  const useRef = (p: PairRef) => run(async () => {
    const r = await authApi.pairUsers(p)
    ref = p
    setUsers(r.users)
    setDevice(r.device ?? null)
    setStep(r.setup ? 'setup' : 'choose')
  })
  if (secret) useRef({ secret })
  // QR de autocadastro lido pela camera do celular: confirma o pedido em andamento
  const signupSecret = takeSignupSecret()
  if (signupSecret) run(async () => { await signupApi.confirm({ secret: signupSecret }); await refreshMe() })

  const showQR = () => run(async () => { await authApi.pairStart(); setStep('waiting') })
  const claim = (name: string) => run(async () => { await authApi.pairClaim(ref, name); await refreshMe() })
  let pName!: HTMLInputElement, pPass!: HTMLInputElement
  const claimPass = (e: Event) => {
    e.preventDefault()
    run(async () => { await authApi.pairClaim(ref, pName.value.trim(), pPass.value); await refreshMe() })
  }

  let setupName!: HTMLInputElement, setupPass!: HTMLInputElement, setupPass2!: HTMLInputElement
  const createAdmin = (e: Event) => {
    e.preventDefault()
    if (setupPass.value !== setupPass2.value) return setErr('As senhas não conferem')
    run(async () => { await authApi.pairClaim(ref, setupName.value.trim(), setupPass.value); await refreshMe() })
  }
  let lName!: HTMLInputElement, lPass!: HTMLInputElement
  const login = (e: Event) => {
    e.preventDefault()
    run(async () => {
      const wait = await authApi.login(lName.value.trim(), lPass.value)
      if (!wait) return refreshMe()
      savePendingLogin(wait.id); setAsked(wait.id); setStep('approval')
    })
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
            <Show when={googleOn()}>
              <button class="google-btn" onClick={() => setStep('google')}><svg width="18" height="18" viewBox="0 0 48 48" aria-hidden="true"><path fill="#FFC107" d="M43.6 20.5H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.4-.4-3.5z"/><path fill="#FF3D00" d="M6.3 14.7l6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z"/><path fill="#4CAF50" d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-7.9l-6.5 5C9.5 39.6 16.2 44 24 44z"/><path fill="#1976D2" d="M43.6 20.5H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.4-.4-3.5z"/></svg> Entrar com Google</button>
            </Show>
            <Show when={!needsSetup()}>
              <button onClick={() => setStep('password')} style={{ padding: '10px' }}>Já tenho conta</button>
              <Show when={signupOn()}>
                <button onClick={() => setStep('signup')} style={{ padding: '10px' }} data-testid="signup-open">Criar minha conta</button>
              </Show>
            </Show>
          </Match>
          <Match when={step() === 'signup'}>
            <Signup onBack={() => setStep('start')} />
          </Match>
          <Match when={step() === 'device'}>
            <Signup device onBack={() => setStep('password')} />
          </Match>
          <Match when={step() === 'google'}>
            <GoogleLogin onBack={() => setStep('start')} />
          </Match>
          <Match when={step() === 'approval' && asked()}>
            <LoginApproval id={asked()!} onEnd={(m) => { setErr(m ?? ''); setStep('password') }} />
          </Match>
          <Match when={step() === 'waiting'}>
            <p>Leia o QR que apareceu no projetor ou digite o código mostrado abaixo dele.</p>
            <input class="code" inputmode="numeric" maxlength={6} autofocus placeholder="000000" aria-label="Código do projetor"
              onInput={(e) => { const v = e.currentTarget.value.replace(/\D/g, ''); e.currentTarget.value = v; if (v.length === 6) useRef({ code: v }) }} />
            <QrScanButton disabled={busy()} onError={setErr} onText={(t) => {
              const r = pairRefFrom(t)
              if (r) useRef(r)
              else setErr('Esse QR não é o de login do projetor.')
            }} />
            <button onClick={showQR} disabled={busy()} style={{ padding: '10px' }}>Mostrar de novo</button>
          </Match>
          <Match when={step() === 'choose'}>
            <p>Como você quer entrar?</p>
            <For each={opts()}>
              {(o) => (
                <Switch>
                  <Match when={o.kind === 'device' && o}>
                    {(d) => <button class="primary" disabled={busy()} onClick={() => claim(d().user.name)}>Continuar como {d().user.display || d().user.name}</button>}
                  </Match>
                  <Match when={o.kind === 'google'}>
                    <button class="google-btn" onClick={() => setStep('google')}>Entrar com Google</button>
                  </Match>
                  <Match when={o.kind === 'qr' && o}>
                    {(q) => <button class="opt" disabled={busy()} onClick={() => claim(q().user.name)}>{q().user.display || q().user.name}</button>}
                  </Match>
                  <Match when={o.kind === 'password'}>
                    <button onClick={() => setStep('pairpass')} style={{ padding: '10px' }}>Outra conta (senha)</button>
                  </Match>
                  <Match when={o.kind === 'signup'}>
                    <button onClick={() => setStep('signup')} style={{ padding: '10px' }}>Criar conta</button>
                  </Match>
                </Switch>
              )}
            </For>
            <p class="muted" style={{ 'font-size': '12px' }}>Contas de administrador sempre pedem a senha ou o Google, a menos que este aparelho já esteja lembrado.</p>
          </Match>
          <Match when={step() === 'pairpass'}>
            <form class="opts" onSubmit={claimPass}>
              <input ref={pName} placeholder="Nome" aria-label="Nome" autocomplete="username" required />
              <input ref={pPass} type="password" placeholder="Senha" aria-label="Senha" autocomplete="current-password" required />
              <button class="primary" type="submit" disabled={busy()}>Entrar</button>
            </form>
            <button onClick={() => setStep('choose')} style={{ padding: '10px' }}>Voltar</button>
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
            <Show when={signupOn()}>
              <button onClick={() => setStep('device')} style={{ padding: '10px' }}>Confirmar pelo projetor (aparelho novo)</button>
            </Show>
            <button onClick={() => setStep('start')} style={{ padding: '10px' }}>Usar QR</button>
          </Match>
        </Switch>
        <Show when={err() && step() !== 'signup' && step() !== 'device'}><p class="danger" role="alert" style={{ margin: 0 }}>{err()}</p></Show>
      </div>
    </div>
  )
}
