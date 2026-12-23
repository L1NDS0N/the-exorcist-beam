import { For, Match, Show, Switch, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type CastState, type PlayerStatus } from '../lib/api'
import { notify } from '../lib/store'
import { guest } from '../lib/auth'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { CastPlayer } from '../components/CastPlayer'
import type { IconName } from '../lib/icons'
import { canCamera, canShare, facing, flipCamera, hasTorch, inApp, micOn, toggleMic, isAndroid, openPhoneMirror, phoneApkUrl, shareMsg, shareSource, shareState, startCamera, startShare, stopShare, toggleTorch, torchOn } from '../lib/share'
import { AsyncButton } from '../components/AsyncButton'
import { AdbMirrorCard } from './AdbMirrorCard'
import { canTalk, talkDown, talkLevel, talkMsg, talkState, talkUp } from '../lib/talk'

const kindIcon = (k: string): IconName => (k === 'audio' ? 'volUp' : k === 'image' ? 'camera' : k === 'web' ? 'link' : 'play')

/** Celular Android: o app emissor (Beam Espelho) manda tela + som; o painel so entrega o ticket. */
function PhoneMirror() {
  const go = async () => {
    try {
      const { ticket } = await api.phoneTicket()
      openPhoneMirror(location.origin, ticket)
    } catch (e) { notify((e as Error).message) }
  }
  return (
    <>
      <AsyncButton class="primary" run={go} tip="Abre o app Beam Espelho para mandar a tela e o som do celular ao projetor" testid="phone-mirror">
        <Icon name="screenShare" /> Espelhar a tela do celular
      </AsyncButton>
      <Show when={!inApp()}><p class="hint" style={{ margin: 0 }}>Precisa do app <b>Beam Espelho</b> (Android 10+); sem ele, o botão leva ao download. <a href={phoneApkUrl} data-tip="Baixar o app emissor (APK)">Baixar o app</a></p></Show>
    </>
  )
}

function ShareCard() {
  return (
    <section class="card">
      <div class="card-head">
        <h2>Compartilhar tela</h2>
        <span class="info" tabindex="0" aria-label="Sobre o compartilhamento" data-tip="Como no Meet: escolha a tela inteira, uma janela ou uma aba do navegador. O vídeo vai direto para o projetor pela rede local, sem passar pela internet. Abas compartilham o som também.">i</span>
      </div>
      <Show when={canShare && !isAndroid} fallback={isAndroid ? <PhoneMirror /> :
        <p class="hint" style={{ margin: 0 }}>O navegador do celular não permite compartilhar a tela. Use num computador (Chrome, Edge ou Firefox), o app Beam Espelho num Android, ou envie fotos e vídeos abaixo.</p>
      }>
        <Switch>
          <Match when={shareState() === 'off' || shareState() === 'error' || shareSource() !== 'screen'}>
            <button class="primary with-icon" onClick={startShare} data-testid="share-start">
              <Icon name="screenShare" /> Compartilhar tela, janela ou aba
            </button>
          </Match>
          <Match when={true}>
            <div class="share-live">
              <span class={shareState() === 'live' ? 'dot on' : 'dot'} />
              <span style={{ flex: 1 }}>{shareState() === 'live' ? 'Ao vivo no projetor' : shareState() === 'starting' ? 'Escolha o que compartilhar…' : 'Abrindo no projetor…'}</span>
              <button class="with-icon" onClick={() => stopShare()} data-testid="share-stop"><Icon name="stop" /> Parar</button>
            </div>
          </Match>
        </Switch>
        <Show when={shareMsg() && shareSource() === 'screen'}><p class="error" style={{ margin: 0 }}>{shareMsg()}</p></Show>
      </Show>
    </section>
  )
}

/** Falar no projetor ao vivo (#12): segure para falar, como interfone. */
function TalkCard() {
  const down = (e: PointerEvent) => {
    if (e.button !== 0) return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    talkDown()
  }
  const label = () => ({ off: 'Segure para falar', error: 'Segure para falar', opening: 'Abrindo o microfone…', ready: 'Segure para falar', talking: 'Falando no projetor…', busy: 'Aguarde a vez' })[talkState()]
  return (
    <section class="card">
      <div class="card-head">
        <h2>Falar no projetor</h2>
        <span class="info" tabindex="0" aria-label="Sobre falar no projetor" data-tip="Segure o botão (ou a tecla F no computador) e a sua voz sai ao vivo no alto-falante do projetor, com a mídia abaixada. Um por vez. O microfone fecha sozinho 30 s depois de soltar. Perto do projetor pode dar microfonia.">i</span>
      </div>
      <Show when={canTalk} fallback={<p class="hint" style={{ margin: 0 }}>O microfone só funciona pelo endereço seguro (Config › Endereço seguro).</p>}>
        <div class="talk-row">
          <button class={`talk-btn${talkState() === 'talking' ? ' on' : ''}`} data-testid="talk-hold" aria-pressed={talkState() === 'talking' ? 'true' : 'false'}
            onPointerDown={down} onPointerUp={talkUp} onPointerCancel={talkUp} onLostPointerCapture={talkUp} onContextMenu={(e) => e.preventDefault()}>
            <Icon name="mic" /> {label()}
          </button>
          <div class="talk-meter" aria-hidden="true"><span style={{ width: `${Math.round(talkLevel() * 100)}%` }} /></div>
        </div>
        <Show when={talkMsg()}><p class={talkState() === 'error' ? 'error' : 'hint'} style={{ margin: 0 }} data-testid="talk-msg">{talkMsg()}</p></Show>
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
        <span class="info" tabindex="0" aria-label="Sobre a câmera ao vivo" data-tip="Mostra a câmera do celular na parede, pela rede local. O som só vai se você ligar o Microfone. Com o celular bloqueado ou em outro app, o navegador pausa a câmera.">i</span>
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
            <AsyncButton class={micOn() ? 'primary' : ''} run={toggleMic} testid="camera-mic">
              <Icon name="mic" /> {micOn() ? 'Desligar microfone' : 'Microfone'}
            </AsyncButton>
            <span class="info" tabindex="0" aria-label="Sobre o microfone" data-tip="Perto do projetor o som volta para o microfone e pode dar microfonia (apito). Afaste o celular ou abaixe o volume.">i</span>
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
  let holdUntil = 0 // o player demora a gravar o estado: logo apos um comando, a leitura ainda e a antiga
  const load = () => api.cast().then((v) => { if (Date.now() >= holdUntil) setSt(v) }).catch(() => {})
  let timer = 0
  onSettled(() => { load(); timer = window.setInterval(() => { if (document.visibilityState === 'visible') load() }, 2000) })
  onCleanup(() => clearInterval(timer))
  const ctl = async (cmd: string, v = '', patch: Partial<PlayerStatus> = {}) => {
    const cur = st()
    if (cur?.status) setSt({ ...cur, status: { ...cur.status, ...patch } })
    holdUntil = Infinity
    try {
      await api.castControl(cmd, v)
      holdUntil = Date.now() + 500
      setTimeout(load, 600)
    } catch (e) { holdUntil = 0; load(); notify((e as Error).message) }
  }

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
      <Show when={!guest()}>
        <TalkCard />
        <CameraCard />
        <ShareCard />
        <AdbMirrorCard />
      </Show>

      <section class="card">
        <div class="card-head">
          <h2>Enviar mídia</h2>
          <span class="info" tabindex="0" aria-label="Sobre o envio" data-tip="Vídeos, músicas e fotos vão para o projetor e tocam no player dele. Links de YouTube abrem no app de YouTube do projetor. Os arquivos são apagados ao sair da fila.">i</span>
        </div>
        <label class={sending() ? 'drop busy' : 'drop'}>
          <Icon name="upload" />
          <span>{sending() ? `Enviando ${sending()}…` : 'Escolher vídeos, músicas ou fotos'}</span>
          <input ref={file} type="file" multiple accept="video/*,audio/*,image/*,.mkv,.m3u8" onChange={send} disabled={!!sending()} data-testid="cast-file" />
        </label>
        <form onSubmit={addLink} class="link-row">
          <input ref={link} type="url" placeholder="Ou cole um link (YouTube, mp4, mp3, m3u8…)" aria-label="Link de mídia" data-testid="cast-link" />
          <button class="primary with-icon" type="submit"><Icon name="play" /> Tocar</button>
        </form>
      </section>

      <Show when={s()}>
        {(p) => <CastPlayer s={p()} ctl={ctl} step={(n) => api.castPlay('', n).then(load).catch((e) => notify((e as Error).message))} />}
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
