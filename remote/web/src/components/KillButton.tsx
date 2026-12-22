import { createSignal } from 'solid-js'
import { Icon } from './Icon'
import { Spinner } from './AsyncButton'
import type { Proc } from '../lib/api'
import { killQuestion, killTip } from '../lib/procs'

/** Encerrar um processo da lista do Monitor (so admin). Protegido = desabilitado com o motivo. */
export function KillButton(p: { proc: Proc; kill: (pid: number) => Promise<unknown>; done: () => void }) {
  const [busy, setBusy] = createSignal(false)
  const click = async () => {
    if (busy() || p.proc.protected) return
    if (!confirm(killQuestion(p.proc))) return
    setBusy(true)
    try {
      await p.kill(p.proc.pid)
    } catch (e) {
      alert(`Não deu para encerrar: ${e instanceof Error ? e.message : e}`)
    } finally {
      setBusy(false)
      p.done()
    }
  }
  const tip = () => killTip(p.proc)
  return (
    <button class="icon-btn small" data-tip={tip()} aria-label={tip()} data-testid={`kill-${p.proc.pid}`}
      aria-disabled={p.proc.protected ? 'true' : undefined} aria-busy={busy() ? 'true' : undefined}
      disabled={busy()} onClick={click}>
      {busy() ? <Spinner /> : <Icon name={p.proc.protected ? 'lock' : 'close'} />}
    </button>
  )
}
