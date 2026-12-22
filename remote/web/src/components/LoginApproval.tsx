import { createSignal, onCleanup } from 'solid-js'
import { authApi, refreshMe } from '../lib/auth'

const KEY = 'exb-login-pedido'

/** Pedido de login que ficou esperando o projetor (sobrevive a fechar a aba). */
export const pendingLogin = () => localStorage.getItem(KEY)
export const savePendingLogin = (id: string) => localStorage.setItem(KEY, id)

/** Senha certa, falta o Autorizar no projetor. Ignorado, o pedido vale por 24 h no app do projetor. */
export function LoginApproval(p: { id: string; onEnd: (message?: string) => void }) {
  const [slow, setSlow] = createSignal(false)
  const started = Date.now()
  let timer: number | undefined
  onCleanup(() => clearTimeout(timer))

  const end = (message?: string) => { localStorage.removeItem(KEY); p.onEnd(message) }
  const poll = async () => {
    try {
      const { status } = await authApi.loginStatus(p.id)
      if (status === 'ok') { localStorage.removeItem(KEY); await refreshMe(); return }
      if (status !== 'approval') return end('O login foi negado no projetor.')
    } catch (e) {
      // sem rede ou agente reiniciando: segue tentando; o agente respondeu com erro: acabou
      if (!(e instanceof TypeError)) return end((e as Error).message)
    }
    const waited = Date.now() - started > 60_000 // o aviso na tela dura 60 s
    setSlow(waited)
    timer = window.setTimeout(poll, waited ? 5000 : 2000)
  }
  poll()
  return (
    <div class="opts" data-testid="login-approval">
      <p>Confirme no projetor: escolha <b>Autorizar</b> na tela.</p>
      <p class="muted" style={{ 'font-size': '13px' }}>
        {slow() ? 'Ninguém respondeu ainda. O pedido continua valendo: no projetor, abra o The Exorcist Beam, aba Usuários.' : 'Aguardando a resposta…'}
      </p>
      <button onClick={() => end()} style={{ padding: '10px' }}>Cancelar</button>
    </div>
  )
}
