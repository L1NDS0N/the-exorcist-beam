import { Show } from 'solid-js'
import { CardHead } from './CardHead'
import type { Settings } from '../lib/api'

type P = { cfg: Settings; admin: boolean; save: (v: Settings) => void }

/** Timer de luz por inatividade e alerta de superaquecimento (issue #13). */
export function Protection(p: P) {
  const idle = () => p.cfg.idle
  const th = () => p.cfg.thermal
  const setIdle = (k: keyof Settings['idle'], v: number | boolean) => p.save({ ...p.cfg, idle: { ...idle(), [k]: v } })
  const setTh = (k: keyof Settings['thermal'], v: number | boolean) => p.save({ ...p.cfg, thermal: { ...th(), [k]: v } })
  const num = (v: string, fb: number) => (Number.isFinite(Number(v)) && v !== '' ? Number(v) : fb)
  return (
    <>
      <section class="card">
        <CardHead title='Apagar a luz sem uso' info='Neste projetor, apagar a luz deixa a tela preta e mantém o sistema no ar; qualquer botão do controle volta a imagem.' />
        <label class="switch">Ligado
          <input type="checkbox" data-testid="idle-enabled" checked={idle().enabled} disabled={!p.admin} onChange={(e) => setIdle('enabled', e.currentTarget.checked)} />
        </label>
        <Show when={idle().enabled}>
          <label class="field">Apagar depois de (minutos sem uso)
            <input type="number" min="1" max="240" data-testid="idle-minutes" value={idle().minutes} disabled={!p.admin}
              onChange={(e) => setIdle('minutes', num(e.currentTarget.value, 5))} />
          </label>
          <label class="field">Aviso na tela antes de apagar (segundos)
            <input type="number" min="5" max="300" value={idle().warnSeconds} disabled={!p.admin} onChange={(e) => setIdle('warnSeconds', num(e.currentTarget.value, 30))} />
          </label>
          <span class="hint">Conta como uso, além do controle remoto e teclado:</span>
          <label class="switch">Vídeo ou música tocando
            <input type="checkbox" checked={idle().keepIfPlaying} disabled={!p.admin} onChange={(e) => setIdle('keepIfPlaying', e.currentTarget.checked)} />
          </label>
          <label class="switch">Alguém com este painel aberto
            <input type="checkbox" checked={idle().keepIfPanel} disabled={!p.admin} onChange={(e) => setIdle('keepIfPanel', e.currentTarget.checked)} />
          </label>
        </Show>
      </section>
      <section class="card">
        <CardHead title='Proteção contra superaquecimento' info='Com "não perturbe", o aviso não aparece mais. Desmarque aqui para voltar a receber.' />
        <label class="switch">Ligado
          <input type="checkbox" data-testid="thermal-enabled" checked={th().enabled} disabled={!p.admin} onChange={(e) => setTh('enabled', e.currentTarget.checked)} />
        </label>
        <Show when={th().enabled}>
          <label class="field">Avisar a partir de (°C)
            <input type="number" min="50" max="110" value={th().limitC} disabled={!p.admin} onChange={(e) => setTh('limitC', num(e.currentTarget.value, 85))} />
          </label>
          <label class="field">Sem resposta ao aviso, apagar a luz em (segundos)
            <input type="number" min="10" max="600" value={th().noReplySeconds} disabled={!p.admin} onChange={(e) => setTh('noReplySeconds', num(e.currentTarget.value, 60))} />
          </label>
          <label class="field">Avisar de novo se subir mais (°C, 0 = não)
            <input type="number" min="0" max="20" step="0.5" value={th().reAlertDeltaC} disabled={!p.admin} onChange={(e) => setTh('reAlertDeltaC', num(e.currentTarget.value, 3))} />
          </label>
          <label class="field">Avisar de novo após (minutos ainda quente, 0 = não)
            <input type="number" min="0" max="600" value={th().reAlertMinutes} disabled={!p.admin} onChange={(e) => setTh('reAlertMinutes', num(e.currentTarget.value, 0))} />
          </label>
          <label class="switch">Não perturbe (marcado no aviso do projetor)
            <input type="checkbox" data-testid="thermal-dnd" checked={th().dnd} disabled={!p.admin} onChange={(e) => setTh('dnd', e.currentTarget.checked)} />
          </label>
        </Show>
      </section>
    </>
  )
}
