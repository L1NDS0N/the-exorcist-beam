import { For, Match, Show, Switch, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type CastState, type PlayerStatus } from '../lib/api'
import { notify } from '../lib/store'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { CastPlayer } from '../components/CastPlayer'
import type { IconName } from '../lib/icons'
import { canShare, shareMsg, shareState, startShare, stopShare } from '../lib/share'

const kindIcon = (k: string): IconName => (k === 'audio' ? 'volUp' : k === 'image' ? 'camera' : k === 'web' ? 'link' : 'play')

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
          <Match when={shareState() === 'off' || shareState() === 'error'}>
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
        <Show when={shareMsg()}><p class="error" style={{ margin: 0 }}>{shareMsg()}</p></Show>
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
  onSettled(() => { load(); timer = window.setInterval(load, 2000) })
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
