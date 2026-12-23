import { createSignal, For, Show } from 'solid-js'
import { CardHead } from './CardHead'
import { AsyncButton } from './AsyncButton'
import { api, type DevLogs } from '../lib/api'
import { bytes } from '../lib/format'
import { notify } from '../lib/store'

// Ultima medida guardada: mostra na hora ao voltar para a aba e atualiza por baixo (SWR).
const [data, setData] = createSignal<DevLogs>()

/** Logs do aparelho: quanto ocupam no /data e apagar (só administradores). */
export function DevLogsCard() {
  const [pick, setPick] = createSignal<string[]>([])
  const load = async () => {
    try { setData(await api.devLogs()) } catch (e) { notify((e as Error).message) }
  }
  void load()
  const toggle = (id: string, on: boolean) => setPick((p) => on ? [...p, id] : p.filter((x) => x !== id))
  const clear = async () => {
    const d = data()
    const names = d?.groups.filter((g) => pick().includes(g.id)).map((g) => g.label).join(', ')
    if (!confirm(`Apagar ${names}? Não dá para desfazer.`)) return
    try {
      setData(await api.clearDevLogs(pick()))
      setPick([])
      notify('Logs apagados')
    } catch (e) { notify((e as Error).message) }
  }
  return (
    <section class="card" data-testid="devlogs">
      <CardHead title="Armazenamento e logs" info="O Android e o próprio painel gravam registros no armazenamento do projetor. Apagar libera espaço e não desliga nada; os logs voltam a ser escritos aos poucos. O log do painel se limita sozinho a 5 MB. Os dados do painel aparecem só para você saber quanto ocupam: têm limite próprio e não são apagados aqui." />
      <Show when={data()} fallback={
        <div class="skeleton" aria-busy="true" aria-label="Carregando">
          <span class="sk sk-line" /><span class="sk sk-line" style={{ 'margin-top': '10px' }} /><span class="sk sk-line short" style={{ 'margin-top': '10px' }} />
        </div>
      }>
        {(d) => (
          <>
            <For each={d().groups}>{(g) => (
              <label class="switch">
                <span>{g.label} <span class="hint">{bytes(g.bytes)}</span></span>
                <input type="checkbox" data-testid={`devlogs-${g.id}`} checked={pick().includes(g.id)} disabled={g.bytes === 0}
                  onChange={(e) => toggle(g.id, e.currentTarget.checked)} />
              </label>
            )}</For>
            <p class="hint">
              Total em logs: {bytes(d().total)}
              <Show when={d().dataTotal > 0}> · livre no armazenamento: {bytes(d().dataFree)} de {bytes(d().dataTotal)}</Show>
            </p>
            <Show when={d().app?.length}>
              <div data-testid="app-data">
                <p><strong>Dados do painel</strong></p>
                <For each={d().app!}>{(g) => <div class="kv"><span>{g.label}</span><span class="hint">{bytes(g.bytes)}</span></div>}</For>
              </div>
            </Show>
            <AsyncButton class="danger" testid="devlogs-clear" disabled={pick().length === 0} run={clear}>Apagar selecionados</AsyncButton>
          </>
        )}
      </Show>
    </section>
  )
}
