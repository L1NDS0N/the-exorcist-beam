import { Show, createSignal, createEffect } from 'solid-js'
import { disablePush, enablePush, installEvt, pushState, setInstallEvt, swReady } from '../lib/pwa'
import { notify } from '../lib/store'

/** Instalar como app e notificacoes no celular (precisam do endereco seguro ou localhost). */
export function PwaConfig() {
  const [push, setPush] = createSignal<'unsupported' | 'denied' | 'on' | 'off'>('unsupported')
  createEffect(() => swReady(), () => { pushState().then(setPush) })
  const install = async () => {
    const e = installEvt()
    if (!e) return
    await e.prompt()
    if ((await e.userChoice).outcome === 'accepted') setInstallEvt(null)
  }
  const toggle = async () => {
    try {
      if (push() === 'on') { await disablePush(); notify('Notificações desligadas') }
      else { await enablePush(); notify('Notificações ligadas 🔔') }
    } catch (e) { notify((e as Error).message) }
    setPush(await pushState())
  }
  const test = async () => {
    const r = await fetch('/api/push/test', { method: 'POST' })
    notify(r.ok ? `Enviado para ${(await r.json()).sent} aparelho(s)` : 'Não deu para enviar')
  }
  return (
    <section class="card" data-testid="pwa-config">
      <h2>App e notificações</h2>
      <Show when={swReady()} fallback={
        <p class="hint" style={{ margin: 0 }}>Para instalar como app e receber notificações, abra o painel pelo <b>endereço seguro</b> (configure abaixo, em Endereço seguro). Pelo IP, o navegador não permite.</p>
      }>
        <Show when={installEvt()} fallback={<p class="hint" style={{ margin: 0 }}>No iPhone: Compartilhar → Adicionar à Tela de Início. Se já instalou, está tudo certo.</p>}>
          <button data-tip="📲 Instalar o The Exorcist Beam" class="primary" onClick={install}>📲 Instalar o The Exorcist Beam</button>
        </Show>
        <Show when={push() !== 'unsupported'} fallback={<p class="hint">Este navegador não suporta notificações push.</p>}>
          <label class="switch">Avisos no celular (superaquecimento, luz apagando)
            <input type="checkbox" checked={push() === 'on'} disabled={push() === 'denied'} onChange={toggle} data-testid="push-toggle" />
          </label>
          <Show when={push() === 'denied'}><p class="hint">Notificações bloqueadas no navegador: libere nas configurações do site.</p></Show>
          <Show when={push() === 'on'}><button data-tip="Mandar uma notificação de teste para este aparelho" onClick={test}>Enviar notificação de teste</button></Show>
        </Show>
      </Show>
    </section>
  )
}
