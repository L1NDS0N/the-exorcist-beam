import { Show, createSignal } from 'solid-js'
import { authApi, type PairRef } from '../lib/auth'
import { pairRefFrom } from '../lib/qrscan'
import { QrScanButton } from './QrScanButton'
import { Icon } from './Icon'

/**
 * 2º fator: prova de que a pessoa está na sala. Mostra o QR + código no projetor e espera a pessoa
 * ler o QR ou digitar o código. onRef recebe a referência; erros voltam por onError.
 */
export function PresenceStep(p: { onRef: (r: PairRef) => Promise<void>; busy?: boolean; onError: (m: string) => void }) {
  const [shown, setShown] = createSignal(false)
  const [busy, setBusy] = createSignal(false)
  const show = async () => {
    setBusy(true)
    try { await authApi.pairStart(); setShown(true) } catch (e) { p.onError((e as Error).message) } finally { setBusy(false) }
  }
  show()
  const send = async (r: PairRef) => {
    setBusy(true)
    try { await p.onRef(r) } finally { setBusy(false) }
  }
  return (
    <div class="opts" data-testid="presence-step">
      <p>{shown() ? 'Confirme que você está na sala: leia o QR que apareceu no projetor ou digite o código mostrado abaixo dele.' : 'Mostrando o código no projetor…'}</p>
      <input class="code" inputmode="numeric" maxlength={6} autofocus placeholder="000000" aria-label="Código do projetor" disabled={busy() || p.busy}
        onInput={(e) => { const v = e.currentTarget.value.replace(/\D/g, ''); e.currentTarget.value = v; if (v.length === 6) { send({ code: v }); e.currentTarget.value = '' } }} />
      <QrScanButton disabled={busy() || p.busy} onError={p.onError} onText={(t) => {
        const r = pairRefFrom(t)
        if (r) send(r)
        else p.onError('Esse QR não é o de login do projetor.')
      }} />
      <button onClick={show} disabled={busy()} style={{ padding: '10px' }}>
        <Show when={busy()} fallback={<Icon name="cast" />}><span class="spinner" aria-hidden="true" /></Show> Mostrar de novo no projetor
      </button>
    </div>
  )
}
