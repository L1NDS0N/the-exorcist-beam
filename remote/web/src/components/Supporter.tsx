import { Show } from 'solid-js'
import { me } from '../lib/auth'
import { asking, buy, buying, license, playBridge, playUrl, price, setAsking, snooze } from '../lib/license'
import { AsyncButton } from './AsyncButton'
import { CardHead } from './CardHead'

/** Compra no próprio app (versão da loja); em qualquer outro lugar, leva para o app na Google Play. */
function Buy() {
  return (
    <Show when={playBridge()} fallback={
      <>
        <a class="primary" href={playUrl} target="_blank" rel="noreferrer">Ver na Google Play</a>
        <span class="hint">A compra é num celular Android, pelo app The Exorcist Beam, e vale para o projetor todo.</span>
      </>
    }>
      <button class="primary" disabled={buying()} aria-busy={buying() ? 'true' : undefined} onClick={buy}>{price() ? `Comprar licença por ${price()}` : 'Comprar licença'}</button>
    </Show>
  )
}

/** Lembrete simpático: não bloqueia nada e some com um toque. */
export function SupportNote() {
  return (
    <Show when={asking()}>
      <section class="card support" aria-label="Apoie o projeto" data-testid="support-note">
        <p>👻 Esse fantasma está de graça há {license()!.days} {license()!.days === 1 ? 'dia' : 'dias'}. Que tal um cafezinho para o exorcista?</p>
        <div class="support-acts">
          <Buy />
          <button onClick={() => setAsking(false)}>Agora não</button>
          <Show when={me()?.role === 'admin'}><AsyncButton run={snooze}>Lembrar em 30 dias</AsyncButton></Show>
        </div>
      </section>
    </Show>
  )
}

/** Config › Painel: situação da licença e compra a qualquer hora. */
export function LicenseCard() {
  return (
    <Show when={license()?.enabled}>
      <section class="card support" data-testid="license-card">
        <CardHead title="Licença de apoiador" info="Compra única que tira o lembrete e põe o selo no topo do painel. Nenhuma função depende dela." />
        <Show when={license()!.supporter} fallback={<div class="support-acts"><Buy /></div>}>
          <p>👻 Este projetor tem a licença de apoiador. Obrigado!</p>
        </Show>
      </section>
    </Show>
  )
}

export function SupporterBadge() {
  return (
    <Show when={license()?.supporter}>
      <span class="pill lilac" role="img" aria-label="Versão de apoiador" data-tip="Versão de apoiador" data-testid="supporter">👻</span>
    </Show>
  )
}
