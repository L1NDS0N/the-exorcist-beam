import { Show, createSignal, onSettled } from 'solid-js'
import { CardHead } from './CardHead'
import { api, type CertStatus, type Settings } from '../lib/api'
import { notify } from '../lib/store'

/** Endereco seguro opcional (DuckDNS + Let's Encrypt). Sem isso, o painel segue pelo IP. */
export function SecureAddress(p: { cfg: Settings; admin: boolean; save: (v: Settings) => void }) {
  const [st, setSt] = createSignal<CertStatus | null>(null)
  const load = () => api.cert().then(setSt).catch(() => {})
  onSettled(() => { load() })
  let dom!: HTMLInputElement, tok!: HTMLInputElement
  const submit = (e: Event) => {
    e.preventDefault()
    p.save({ ...p.cfg, duckdns: { domain: dom.value.trim(), token: tok.value.trim(), hasToken: p.cfg.duckdns.hasToken } })
    tok.value = ''
    notify('Salvo. Emitindo o certificado (pode levar uns minutos)…')
    setTimeout(load, 4000)
  }
  const url = () => `https://${st()?.domain}${location.port && ':' + location.port}`
  return (
    <section class="card">
      <CardHead title='Endereço seguro (opcional)' info='Libera instalar como app, notificações e microfone. Sem isso, tudo continua funcionando pelo IP.' />
      <Show when={st()?.active}>
        <p data-testid="cert-active">✅ Certificado válido até {new Date(st()!.notAfter!).toLocaleDateString()} · <a href={url()}>{url()}</a></p>
      </Show>
      <Show when={st()?.busy}><p class="muted">Emitindo…</p></Show>
      <Show when={st()?.lastError && !st()?.busy}><p class="error">⚠ {st()!.lastError}</p></Show>
      <Show when={p.admin} fallback={<p class="muted">Só administradores configuram.</p>}>
        <ol class="hint" style={{ margin: 0, 'padding-left': '18px' }}>
          <li>Entre em <a href="https://www.duckdns.org" target="_blank" rel="noreferrer">duckdns.org</a> com sua conta Google</li>
          <li>Crie um nome (ex.: <b>meuprojetor</b>) e copie o <b>token</b> do topo da página</li>
          <li>Cole aqui. O IP do projetor é atualizado sozinho quando mudar.</li>
        </ol>
        <form onSubmit={submit} style={{ display: 'flex', 'flex-direction': 'column', gap: '8px' }}>
          <label class="field">Nome no DuckDNS
            <input ref={dom} value={p.cfg.duckdns.domain.replace('.duckdns.org', '')} placeholder="meuprojetor" data-testid="duck-domain" />
          </label>
          <label class="field">Token {p.cfg.duckdns.hasToken ? '(já salvo; deixe vazio para manter)' : ''}
            <input ref={tok} type="password" autocomplete="off" placeholder="xxxxxxxx-xxxx-…" data-testid="duck-token" />
          </label>
          <div style={{ display: 'flex', gap: '8px' }}>
            <button data-tip="Salvar o domínio e emitir o certificado HTTPS" class="primary" type="submit">Salvar e emitir</button>
            <Show when={p.cfg.duckdns.domain}>
              <button data-tip="Pedir um novo código ao Google" type="button" onClick={() => api.renewCert().then(() => { notify('Tentando de novo…'); setTimeout(load, 4000) }).catch(() => notify('Não deu'))}>Tentar de novo</button>
              <button data-tip="Desligar o endereço seguro" type="button" onClick={() => p.save({ ...p.cfg, duckdns: { domain: '', token: '', hasToken: false } })}>Desligar</button>
            </Show>
          </div>
        </form>
      </Show>
    </section>
  )
}
