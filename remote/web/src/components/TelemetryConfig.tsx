import { For, Show } from 'solid-js'
import { CardHead } from './CardHead'
import type { Settings } from '../lib/api'

const every: [number, string][] = [[10, '10 s (guarda até 8 h)'], [30, '30 s (guarda até 24 h)'], [60, '1 min (guarda até 48 h)']]

/** Gravação de telemetria no projetor (issue #14). */
export function TelemetryConfig(p: { cfg: Settings; admin: boolean; save: (v: Settings) => void }) {
  const t = () => p.cfg.telemetry
  const set = (v: Partial<Settings['telemetry']>) => p.save({ ...p.cfg, telemetry: { ...t(), ...v } })
  return (
    <section class="card">
      <CardHead title="Gravar telemetria" info="O projetor anota temperatura, CPU, RAM, luz e o app aberto. Cada navegador de administrador que abre o painel baixa e guarda o histórico; depois disso, o projetor apaga. O que ninguém busca em 48 h some." />
      <label class="switch">Ligado
        <input type="checkbox" data-testid="telemetry-enabled" checked={t().enabled} disabled={!p.admin} onChange={(e) => set({ enabled: e.currentTarget.checked })} />
      </label>
      <Show when={t().enabled}>
        <label class="field">Medir a cada
          <select data-testid="telemetry-every" value={String(t().seconds)} disabled={!p.admin} onChange={(e) => set({ seconds: Number(e.currentTarget.value) })}>
            <For each={every}>{(i) => <option value={String(i[0])}>{i[1]}</option>}</For>
          </select>
        </label>
        <label class="switch">Não perder o que falta baixar quando o projetor desliga
          <input type="checkbox" data-testid="telemetry-disk" checked={t().disk} disabled={!p.admin} onChange={(e) => set({ disk: e.currentTarget.checked })} />
        </label>
        <p class="hint" style={{ margin: 0 }}>Salva no disco do projetor a cada 5 minutos. Desligado, fica só na memória.</p>
      </Show>
      <Show when={!p.admin}><p class="hint" style={{ margin: 0 }}>Só administradores alteram.</p></Show>
    </section>
  )
}
