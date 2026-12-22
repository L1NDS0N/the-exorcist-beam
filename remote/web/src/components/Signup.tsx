import { Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { beamApp, refreshMe, signupApi, signupSecretFrom } from '../lib/auth'
import { profileApi } from '../lib/profile'
import { Spinner } from './AsyncButton'
import { Icon } from './Icon'

/**
 * Criar conta (ou logar este aparelho numa conta existente) com confirmacao no projetor (#69):
 * o projetor mostra um codigo de 6 digitos e um QR por 2 minutos.
 */
export function Signup(p: { device?: boolean; onBack: () => void }) {
  const [id, setId] = createSignal('')
  const [left, setLeft] = createSignal(0)
  const [err, setErr] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  let display = ''
  let timer: ReturnType<typeof setInterval> | undefined
  onCleanup(() => clearInterval(timer))

  const run = async (fn: () => Promise<void>) => {
    if (busy()) return
    setErr(''); setBusy(true)
    try { await fn() } catch (e) { setErr((e as Error).message) } finally { setBusy(false) }
  }

  let fName!: HTMLInputElement, fUser!: HTMLInputElement, fPass!: HTMLInputElement, fPass2: HTMLInputElement | undefined
  const start = (e: Event) => {
    e.preventDefault()
    if (fPass2 && fPass.value !== fPass2.value) return setErr('As senhas não conferem')
    display = fName?.value.trim() ?? ''
    run(async () => {
      const r = await signupApi.start(fUser.value.trim(), fPass.value, p.device)
      setId(r.id)
      const end = new Date(r.expiresAt).getTime()
      const tick = () => {
        const s = Math.max(0, Math.round((end - Date.now()) / 1000))
        setLeft(s)
        if (!s) { clearInterval(timer); setId(''); setErr('O código expirou. Peça de novo.') }
      }
      tick(); timer = setInterval(tick, 1000)
    })
  }

  const confirm = (c: { code?: string; secret?: string }) => run(async () => {
    await signupApi.confirm({ id: id(), ...c })
    clearInterval(timer)
    if (display) await profileApi.save(display, '').catch(() => undefined)
    await refreshMe()
  })

  // leitor de QR do app Android: devolve o texto lido em window.onBeamQr
  const w = window as unknown as { onBeamQr?: (t: string) => void }
  w.onBeamQr = (t: string) => {
    const s = signupSecretFrom(t)
    if (s) confirm({ secret: s })
    else setErr('Esse QR não é o de confirmação do projetor.')
  }
  onCleanup(() => { delete w.onBeamQr })

  const back = () => {
    if (id()) signupApi.cancel(id()).catch(() => undefined)
    clearInterval(timer)
    p.onBack()
  }

  return (
    <>
      <Switch>
        <Match when={!id()}>
          <p>{p.device ? 'Entrar neste aparelho com sua conta. O projetor vai mostrar um código para confirmar.' : 'Crie sua conta. O projetor vai mostrar um código para confirmar que você está na sala.'}</p>
          <form class="opts" onSubmit={start}>
            <Show when={!p.device}>
              <input ref={fName} placeholder="Seu nome (opcional)" aria-label="Nome de exibição" autocomplete="name" maxlength={40} />
            </Show>
            <input ref={fUser} placeholder="Usuário" aria-label="Usuário" autocomplete="username" required minlength={2} maxlength={32} />
            <input ref={fPass} type="password" placeholder={p.device ? 'Senha' : 'Senha (mín. 6)'} aria-label="Senha"
              autocomplete={p.device ? 'current-password' : 'new-password'} required minlength={p.device ? 1 : 6} />
            <Show when={!p.device}>
              <input ref={fPass2} type="password" placeholder="Repita a senha" aria-label="Repita a senha" autocomplete="new-password" required />
            </Show>
            <button class="primary with-icon" type="submit" disabled={busy()} aria-busy={busy() ? 'true' : undefined}>
              {busy() ? <Spinner /> : <Icon name="cast" />} Pedir código no projetor
            </button>
          </form>
        </Match>
        <Match when={id()}>
          <p>Digite o código que apareceu no projetor{beamApp()?.scanQr ? ' ou leia o QR' : ''}.</p>
          <p class="muted" style={{ 'font-size': '13px' }}>Expira em {Math.floor(left() / 60)}:{String(left() % 60).padStart(2, '0')}</p>
          <input class="code" inputmode="numeric" maxlength={6} autofocus placeholder="000000" aria-label="Código do projetor" disabled={busy()}
            onInput={(e) => { const v = e.currentTarget.value.replace(/\D/g, ''); e.currentTarget.value = v; if (v.length === 6) confirm({ code: v }) }} />
          <Show when={busy()}><p class="muted with-icon"><Spinner /> Confirmando…</p></Show>
          <Show when={beamApp()?.scanQr}>
            <button class="with-icon" onClick={() => beamApp()!.scanQr!()} disabled={busy()} style={{ padding: '10px' }}><Icon name="qrcode" /> Ler QR do projetor</button>
          </Show>
        </Match>
      </Switch>
      <Show when={err()}><p class="danger" role="alert" style={{ margin: 0 }}>{err()}</p></Show>
      <button onClick={back} style={{ padding: '10px' }}>Voltar</button>
    </>
  )
}
