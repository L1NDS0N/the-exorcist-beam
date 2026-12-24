import { Match, Show, Switch } from 'solid-js'
import { api } from '../lib/api'
import { notify } from '../lib/store'
import { canCamera, canShare, facing, flipCamera, hasTorch, inApp, micOn, toggleMic, isAndroid, openPhoneMirror, phoneApkUrl, shareMsg, shareSource, shareState, startCamera, startShare, stopShare, toggleTorch, torchOn } from '../lib/share'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { AdbMirrorCard } from './AdbMirrorCard'

/** O que dá para mostrar ao vivo no projetor: câmera, tela deste aparelho e celular bloqueado. */
export function Sources() {
  return <><CameraCard /><ShareCard /><AdbMirrorCard /></>
}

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
      <Show when={!inApp()}><p class="hint">Precisa do app <b>Beam Espelho</b> (Android 10+); sem ele, o botão leva ao download. <a href={phoneApkUrl} data-tip="Baixar o app emissor (APK)">Baixar o app</a></p></Show>
    </>
  )
}

function ShareCard() {
  return (
    <section class="card">
      <CardHead title="Compartilhar tela" info="Como no Meet: escolha a tela inteira, uma janela ou uma aba do navegador. O vídeo vai direto para o projetor pela rede local, sem passar pela internet. Abas compartilham o som também." />
      <Show when={canShare && !isAndroid} fallback={isAndroid ? <PhoneMirror /> :
        <p class="hint">O navegador do celular não permite compartilhar a tela. Use num computador (Chrome, Edge ou Firefox), o app Beam Espelho num Android, ou mande fotos e vídeos em Enviar mídia.</p>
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
              <span class="grow">{shareState() === 'live' ? 'Ao vivo no projetor' : shareState() === 'starting' ? 'Escolha o que compartilhar…' : 'Abrindo no projetor…'}</span>
              <button class="with-icon" onClick={() => stopShare()} data-testid="share-stop"><Icon name="stop" /> Parar</button>
            </div>
          </Match>
        </Switch>
        <Show when={shareMsg() && shareSource() === 'screen'}><p class="error">{shareMsg()}</p></Show>
      </Show>
    </section>
  )
}

/** Camera do celular ao vivo no projetor (#8), pelo mesmo caminho WebRTC do compartilhar tela. */
function CameraCard() {
  const live = () => shareSource() === 'camera' && shareState() !== 'off' && shareState() !== 'error'
  return (
    <section class="card">
      <CardHead title="Câmera ao vivo" info="Mostra a câmera do celular na parede, pela rede local. O som só vai se você ligar o Microfone. Com o celular bloqueado ou em outro app, o navegador pausa a câmera." />
      <Show when={canCamera} fallback={
        <p class="hint">A câmera só funciona pelo endereço seguro (Config › Endereço seguro).</p>
      }>
        <Show when={live()} fallback={
          <button class="primary with-icon" onClick={startCamera} data-testid="camera-start"><Icon name="camera" /> Mostrar a câmera no projetor</button>
        }>
          <div class="share-live">
            <span class={shareState() === 'live' ? 'dot on' : 'dot'} />
            <span class="grow">{shareState() === 'live' ? 'Câmera ao vivo no projetor' : 'Abrindo no projetor…'}</span>
            <button class="with-icon" onClick={() => stopShare()} data-testid="camera-stop"><Icon name="stop" /> Parar</button>
          </div>
          <div class="row">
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
        <Show when={shareMsg() && shareSource() === 'camera'}><p class="error">{shareMsg()}</p></Show>
      </Show>
    </section>
  )
}
