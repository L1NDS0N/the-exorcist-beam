import { For, Match, Show, Switch, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type CastState } from '../lib/api'
import { notify } from '../lib/store'
import { Icon } from '../components/Icon'
import type { IconName } from '../lib/icons'
import { canCamera, canShare, facing, flipCamera, hasTorch, shareMsg, shareSource, shareState, startCamera, startShare, stopShare, toggleTorch, torchOn } from '../lib/share'

const fmt = (ms: number) => {
  const s = Math.max(0, Math.floor(ms / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}
const speeds = ['0.5', '1', '1.25', '1.5', '2']
const boosts: [string, string][] = [['0', 'Normal'], ['600', '+6 dB'], ['1200', '+12 dB']]
const kindIcon = (k: string): IconName => (k === 'audio' ? 'volUp' : k === 'image' ? 'camera' : k === 'web' ? 'link' : 'play')

/** Botao de icone com tooltip (regra #23). */
function IconBtn(p: { icon: IconName; tip: string; onClick: () => void; primary?: boolean; testid?: string }) {
  return (
    <button class={p.primary ? 'icon-btn primary' : 'icon-btn'} aria-label={p.tip} data-tip={p.tip} onClick={p.onClick} data-testid={p.testid}>
      <Icon name={p.icon} />
    </button>
  )
}

/** Segmentado no padrao do sistema (.seg). */
function Seg(p: { label: string; items: [string, string][]; value: string; onPick: (v: string) => void }) {
  return (
    <div class="field">
      {p.label}
      <div class="seg" role="group" aria-label={p.label} style={{ 'grid-template-columns': `repeat(${p.items.length}, 1fr)` }}>
        <For each={p.items}>{(it) => (
          <button aria-pressed={String(p.value === it[0]) as 'true' | 'false'} onClick={() => p.onPick(it[0])} data-tip={`${p.label}: ${it[1]}`}>{it[1]}</button>
        )}</For>
      </div>
    </div>
  )
}

function ShareCard() {
  return (
    <section class="card">
      <div class="card-head">
        <h2>Compartilhar tela</h2>
        <span class="info" tabindex="0" aria-label="Sobre o compartilhamento" data-tip="Como no Meet: escolha a tela inteira, uma janela ou uma aba do navegador. O vídeo vai direto para o projetor pela rede local, sem passar pela internet. Abas compartilham o som também.">i</span>
      </div>
      <Show when={canShare} fallback={
        <p class="hint" style={{ margin: 0 }}>O navegador do celular não permite compartilhar a tela. Use num computador (Chrome, Edge ou Firefox) ou envie fotos e vídeos abaixo.</p>
      }>
        <Switch>
          <Match when={shareState() === 'off' || shareState() === 'error' || shareSource() !== 'screen'}>
            <button class="primary with-icon" onClick={startShare} data-tip="Escolher tela, janela ou aba para mostrar no projetor" data-testid="share-start">
              <Icon name="screenShare" /> Compartilhar tela, janela ou aba
            </button>
          </Match>
          <Match when={true}>
            <div class="share-live">
              <span class={shareState() === 'live' ? 'dot on' : 'dot'} />
              <span style={{ flex: 1 }}>{shareState() === 'live' ? 'Ao vivo no projetor' : shareState() === 'starting' ? 'Escolha o que compartilhar…' : 'Abrindo no projetor…'}</span>
              <button class="with-icon" onClick={() => stopShare()} data-tip="Parar de mostrar no projetor" data-testid="share-stop"><Icon name="stop" /> Parar</button>
            </div>
          </Match>
        </Switch>
        <Show when={shareMsg() && shareSource() === 'screen'}><p class="error" style={{ margin: 0 }}>{shareMsg()}</p></Show>
      </Show>
    </section>
  )
}

/** Camera do celular ao vivo no projetor (#8), pelo mesmo caminho WebRTC do compartilhar tela. */
function CameraCard() {
  const live = () => shareSource() === 'camera' && shareState() !== 'off' && shareState() !== 'error'
  return (
    <section class="card">
      <div class="card-head">
        <h2>Câmera ao vivo</h2>
        <span class="info" tabindex="0" aria-label="Sobre a câmera ao vivo" data-tip="Mostra a câmera do celular na parede, pela rede local. Vai sem som, para não dar microfonia. Com o celular bloqueado ou em outro app, o navegador pausa a câmera.">i</span>
      </div>
      <Show when={canCamera} fallback={
        <p class="hint" style={{ margin: 0 }}>A câmera só funciona pelo endereço seguro (Config › Endereço seguro).</p>
      }>
        <Show when={live()} fallback={
          <button class="primary with-icon" onClick={startCamera} data-testid="camera-start"><Icon name="camera" /> Mostrar a câmera no projetor</button>
        }>
          <div class="share-live">
            <span class={shareState() === 'live' ? 'dot on' : 'dot'} />
            <span style={{ flex: 1 }}>{shareState() === 'live' ? 'Câmera ao vivo no projetor' : 'Abrindo no projetor…'}</span>
            <button class="with-icon" onClick={() => stopShare()} data-testid="camera-stop"><Icon name="stop" /> Parar</button>
          </div>
          <div style={{ display: 'flex', gap: '8px', 'flex-wrap': 'wrap' }}>
            <button class="with-icon" onClick={flipCamera} data-testid="camera-flip">
              <Icon name="cameraRotate" /> {facing() === 'environment' ? 'Usar a frontal' : 'Usar a traseira'}
            </button>
            <Show when={hasTorch()}>
              <button class="with-icon" aria-pressed={String(torchOn()) as 'true' | 'false'} onClick={toggleTorch}>
                <Icon name="bulb" /> {torchOn() ? 'Apagar lanterna' : 'Lanterna'}
              </button>
            </Show>
          </div>
        </Show>
        <Show when={shareMsg() && shareSource() === 'camera'}><p class="error" style={{ margin: 0 }}>{shareMsg()}</p></Show>
      </Show>
    </section>
  )
}

/** Enviar midia e compartilhar tela. So consulta o estado do player enquanto esta tela esta aberta. */
export function Media() {
  const [st, setSt] = createSignal<CastState | null>(null)
  const [sending, setSending] = createSignal('')
  const load = () => api.cast().then(setSt).catch(() => {})
  let timer = 0
  onSettled(() => { load(); timer = window.setInterval(load, 2000) })
  onCleanup(() => clearInterval(timer))
  const ctl = (cmd: string, v = '') => api.castControl(cmd, v).then(load).catch((e) => notify((e as Error).message))

  let file!: HTMLInputElement
  const send = async () => {
    const fs = Array.from(file.files ?? [])
    for (const [i, f] of fs.entries()) {
      setSending(`${f.name} (${i + 1}/${fs.length})`)
      try { await api.castUpload(f, i === 0 && !st()?.status) } catch (e) { notify((e as Error).message) }
    }
    setSending(''); file.value = ''; load()
  }
  let link!: HTMLInputElement
  const addLink = async (e: Event) => {
    e.preventDefault()
    if (!link.value.trim()) return
    try { await api.castLink(link.value, true); link.value = ''; load() } catch (err) { notify((err as Error).message) }
  }
  const s = () => st()?.status
  return (
    <>
      <CameraCard />
      <ShareCard />

      <section class="card">
        <div class="card-head">
          <h2>Enviar mídia</h2>
          <span class="info" tabindex="0" aria-label="Sobre o envio" data-tip="Vídeos, músicas e fotos vão para o projetor e tocam no player dele. Links de YouTube abrem no app de YouTube do projetor. Os arquivos são apagados ao sair da fila.">i</span>
        </div>
        <label class={sending() ? 'drop busy' : 'drop'} data-tip="Escolher vídeos, músicas ou fotos deste aparelho">
          <Icon name="upload" />
          <span>{sending() ? `Enviando ${sending()}…` : 'Escolher vídeos, músicas ou fotos'}</span>
          <input ref={file} type="file" multiple accept="video/*,audio/*,image/*,.mkv,.m3u8" onChange={send} disabled={!!sending()} data-testid="cast-file" />
        </label>
        <form onSubmit={addLink} class="link-row">
          <input ref={link} type="url" placeholder="Ou cole um link (YouTube, mp4, mp3, m3u8…)" aria-label="Link de mídia" data-testid="cast-link" />
          <button class="primary with-icon" type="submit" data-tip="Tocar o link no projetor"><Icon name="play" /> Tocar</button>
        </form>
      </section>

      <Show when={s()}>
        {(p) => (
          <section class="card" data-testid="cast-player">
            <div class="card-head">
              <h2 class="player-title">{p().title}</h2>
              <IconBtn icon="close" tip="Fechar o player no projetor" onClick={() => ctl('stop')} />
            </div>
            <Show when={p().kind !== 'image'}>
              <input type="range" class="seek" min="0" max={p().duration || 1} value={p().position} aria-label="Posição"
                onChange={(e) => ctl('seek', String(Math.round(+e.currentTarget.value)))} />
              <div class="time"><span>{fmt(p().position)}</span><span>{fmt(p().duration)}</span></div>
              <div class="cast-btns">
                <IconBtn icon="prev" tip="Anterior da fila" onClick={() => api.castPlay('', -1).then(load)} />
                <IconBtn icon="back10" tip="Voltar 10 segundos" onClick={() => ctl('rel', '-10000')} />
                <IconBtn icon={p().playing ? 'pause' : 'play'} tip={p().playing ? 'Pausar' : 'Tocar'} primary onClick={() => ctl('toggle')} />
                <IconBtn icon="fwd10" tip="Avançar 10 segundos" onClick={() => ctl('rel', '10000')} />
                <IconBtn icon="next" tip="Próximo da fila" onClick={() => api.castPlay('', 1).then(load)} />
              </div>
              <Seg label="Velocidade" items={speeds.map((v) => [v, `${v}×`])} value={String(p().speed)} onPick={(v) => ctl('speed', v)} />
              <Seg label="Volume extra" items={boosts} value={String(p().boost)} onPick={(v) => ctl('boost', v)} />
              <Show when={p().presets?.length}>
                <label class="field">Equalizador
                  <select value={String(p().eq)} onChange={(e) => ctl('eq', e.currentTarget.value)}>
                    <option value="-1">Normal</option>
                    <For each={p().presets}>{(n, i) => <option value={String(i())}>{n}</option>}</For>
                  </select>
                </label>
              </Show>
            </Show>
          </section>
        )}
      </Show>

      <Show when={st()?.queue.length}>
        <section class="card">
          <h2>Fila</h2>
          <div class="queue">
            <For each={st()!.queue}>{(it, i) => (
              <div class={i() === st()!.current ? 'q-item current' : 'q-item'} data-testid="cast-item">
                <Icon name={kindIcon(it.kind)} />
                <span class="q-name">{it.name}</span>
                <IconBtn icon="play" tip={`Tocar ${it.name}`} onClick={() => api.castPlay(it.id, 0).then(load)} />
                <IconBtn icon="close" tip="Tirar da fila" onClick={() => api.castRemove(it.id).then(load)} />
              </div>
            )}</For>
          </div>
        </section>
      </Show>
    </>
  )
}
