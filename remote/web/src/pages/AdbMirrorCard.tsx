import { For, Match, Show, Switch, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type AdbMirrorStatus } from '../lib/api'
import { phoneAppName, phoneApps } from '../lib/phoneapps'
import { notify } from '../lib/store'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { Skeleton } from '../components/Skeleton'
import { AsyncButton } from '../components/AsyncButton'

/**
 * Espelho pela Depuracao por Wi-Fi do Android 11+ (#7): o projetor pareia pelo QR e abre o
 * celular numa tela virtual, que continua funcionando com o celular bloqueado.
 * Consulta o estado so enquanto o card esta aberto.
 */
export function AdbMirrorCard() {
  const [st, setSt] = createSignal<AdbMirrorStatus | null>(null)
  const [off, setOff] = createSignal(false) // agente sem o recurso (modo simulado)
  const load = () => api.adbMirror().then(setSt).catch(() => { if (!st()) { setOff(true); clearInterval(timer) } })
  let timer = 0
  onSettled(() => { load(); timer = window.setInterval(() => { if (document.visibilityState === 'visible') load() }, 2000) })
  onCleanup(() => clearInterval(timer))
  const run = (f: () => Promise<AdbMirrorStatus>) => async () => {
    try { setSt(await f()) } catch (e) { notify((e as Error).message) }
  }
  const openApp = async (e: { currentTarget: HTMLSelectElement }) => {
    const app = e.currentTarget.value
    e.currentTarget.value = ''
    try { await api.adbMirrorApp(app); notify(`Abrindo ${phoneAppName(app)}`) } catch (x) { notify((x as Error).message) }
  }
  const busy = () => st()?.state === 'pareando' || st()?.state === 'conectando' || st()?.state === 'espelhando'
  return (
    <Show when={!off()}>
    <section class="card" data-testid="adb-mirror">
      <CardHead title="Celular bloqueado no projetor" info="Usa a Depuração por Wi-Fi do Android 11 ou mais novo. O celular abre uma tela virtual só para o projetor, com som, e ela continua funcionando com o celular bloqueado. É preciso ligar as Opções do desenvolvedor uma vez. Nada é instalado no celular, e o servidor de espelho some quando você para." />
      <Show when={st()} fallback={<Skeleton />}>
        {(s) => (
          <Switch>
            <Match when={s().state === 'pareando'}>
              <ol class="hint" style={{ margin: 0, 'padding-left': '1.2em' }}>
                <li>No celular, abra <b>Configurações › Opções do desenvolvedor › Depuração por Wi-Fi</b> e ligue.</li>
                <li>Toque em <b>Parear dispositivo com QR code</b>.</li>
                <li>Leia o QR que apareceu no projetor. O celular precisa estar no mesmo Wi-Fi.</li>
              </ol>
              <div class="share-live">
                <span class="dot" />
                <span class="grow">Esperando o celular ler o QR…</span>
                <AsyncButton run={run(api.adbMirrorStop)}><Icon name="stop" /> Cancelar</AsyncButton>
              </div>
            </Match>
            <Match when={s().state === 'conectando' || s().state === 'espelhando'}>
              <div class="share-live">
                <span class={s().state === 'espelhando' ? 'dot on' : 'dot'} />
                <span class="grow">{s().state === 'espelhando' ? 'Celular ao vivo no projetor. Pode bloquear o celular.' : 'Conectando ao celular…'}</span>
                <AsyncButton run={run(api.adbMirrorStop)} testid="adb-mirror-stop"><Icon name="stop" /> Parar</AsyncButton>
              </div>
              <Show when={s().apps?.length}>
                <label class="field">Abrir um app do celular
                  <select value="" onChange={openApp}>
                    <option value="" disabled>Escolha o app…</option>
                    <For each={phoneApps(s().apps!)} keyed={(x) => x.id}>{(x) => <option value={x().id}>{x().name}</option>}</For>
                  </select>
                </label>
              </Show>
            </Match>
            <Match when={!s().paired}>
              <p class="hint">Na primeira vez, pareie o celular com o projetor.</p>
              <AsyncButton class="primary" run={run(api.adbMirrorPair)} testid="adb-mirror-pair"><Icon name="qrcode" /> Parear celular (QR no projetor)</AsyncButton>
            </Match>
            <Match when={true}>
              <p class="hint">Antes, ligue a <b>Depuração por Wi-Fi</b> no celular.</p>
              <div class="row">
                <AsyncButton class="primary" run={run(() => api.adbMirrorStart())} testid="adb-mirror-start"><Icon name="lock" /> Espelhar com o celular bloqueado</AsyncButton>
                <AsyncButton run={run(api.adbMirrorPair)}><Icon name="qrcode" /> Parear de novo</AsyncButton>
                <AsyncButton run={run(api.adbMirrorForget)}>Esquecer celular</AsyncButton>
              </div>
            </Match>
          </Switch>
        )}
      </Show>
      <Show when={!busy() && st()?.msg}><p class={st()?.state === 'erro' ? 'error' : 'hint'}>{st()?.msg}</p></Show>
    </section>
    </Show>
  )
}
