import { Show, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type CastItem, type CastState, type PlayerStatus } from '../lib/api'
import { notify } from '../lib/store'
import { guest, mayTalk } from '../lib/auth'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { CastPlayer } from '../components/CastPlayer'
import { Skeleton } from '../components/Skeleton'
import { SortList } from '../components/SortList'
import type { IconName } from '../lib/icons'
import { moveTo } from '../lib/sort'
import { thumbOf } from '../lib/thumb'
import { canTalk, talkDown, talkLevel, talkMsg, talkState, talkUp } from '../lib/talk'

const kindIcon = (k: string): IconName => (k === 'audio' ? 'volUp' : k === 'image' ? 'photo' : k === 'web' ? 'link' : 'play')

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
      <CardHead title="Falar no projetor" info="Segure o botão (ou a tecla F no computador) e a sua voz sai ao vivo no alto-falante do projetor, com a mídia abaixada. Um por vez. O microfone fecha sozinho 30 s depois de soltar. Perto do projetor pode dar microfonia." />
      <Show when={canTalk} fallback={<p class="hint">O microfone só funciona pelo endereço seguro (Config › Endereço seguro).</p>}>
        <div class="talk-row">
          <button class={`talk-btn${talkState() === 'talking' ? ' on' : ''}`} data-testid="talk-hold" aria-pressed={talkState() === 'talking' ? 'true' : 'false'}
            onPointerDown={down} onPointerUp={talkUp} onPointerCancel={talkUp} onLostPointerCapture={talkUp} onContextMenu={(e) => e.preventDefault()}>
            <Icon name="mic" /> {label()}
          </button>
          <div class="talk-meter" aria-hidden="true"><span style={{ width: `${Math.round(talkLevel() * 100)}%` }} /></div>
        </div>
        <Show when={talkMsg()}><p class={talkState() === 'error' ? 'error' : 'hint'} data-testid="talk-msg">{talkMsg()}</p></Show>
      </Show>
    </section>
  )
}
/** Enviar mídia: o player em cima, a fila e o campo para juntar mais. So consulta o estado do player enquanto esta tela esta aberta. */
export function Media() {
  const [st, setSt] = createSignal<CastState | null>(null)
  const [sending, setSending] = createSignal('')
  const [ready, setReady] = createSignal(false) // a tela nasce pronta: o player não empurra o botão de falar depois
  let holdUntil = 0 // o player demora a gravar o estado: logo apos um comando, a leitura ainda e a antiga
  const load = () => api.cast().then((v) => { if (Date.now() >= holdUntil) setSt(v) }).catch(() => {})
  let timer = 0
  onSettled(() => { load().finally(() => setReady(true)); timer = window.setInterval(() => { if (document.visibilityState === 'visible') load() }, 2000) })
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
      try {
        const it = await api.castUpload(f, i === 0 && !st()?.status)
        thumbOf(f).then((b) => b && api.castThumb(it.id, b)).then(load).catch(() => {}) // sem miniatura, fica o ícone
      } catch (e) { notify((e as Error).message) }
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
  const reorder = async (id: string, to: number) => {
    const cur = st()!
    const playing = cur.queue[cur.current]?.id
    const queue = moveTo(cur.queue, cur.queue.findIndex((x) => x.id === id), to)
    setSt({ ...cur, queue, current: Math.max(0, queue.findIndex((x) => x.id === playing)) })
    holdUntil = Infinity
    try { await api.castMove(id, to) } catch (e) { notify((e as Error).message) }
    holdUntil = 0; load()
  }
  const setAuto = async (box: HTMLInputElement) => {
    const on = box.checked
    holdUntil = Infinity
    setSt({ ...st()!, auto: on })
    try { await api.castAuto(on) } catch (e) { box.checked = !on; notify((e as Error).message) }
    holdUntil = 0; load()
  }
  return (
    <Show when={ready()} fallback={<section class="card"><Skeleton n={3} /></section>}>
      <Show when={s()}>
        {(p) => <CastPlayer s={p()} place={st()!.queue.length > 1 ? `${st()!.current + 1} de ${st()!.queue.length} na fila` : ''} ctl={ctl} step={(n) => api.castPlay('', n).then(load).catch((e) => notify((e as Error).message))} />}
      </Show>

      <Show when={st()?.queue.length}>
        <section class="card">
          <CardHead title="Fila" info={st()!.queue.length > 1 ? 'Com "Tocar em sequência" ligado, ao acabar um vídeo ou música o projetor passa para o próximo. Fotos esperam o seu toque, e link do YouTube abre no app dele: a sequência para ali. Se alguém sair do player ou apagar a luz, ela também para.' : undefined} />
          <Show when={st()!.queue.length > 1}>
            <label class="switch">Tocar em sequência
              <input type="checkbox" checked={st()!.auto} onChange={(e) => setAuto(e.currentTarget)} data-testid="cast-auto" />
            </label>
          </Show>
          <SortList<CastItem> class="queue" items={st()!.queue} id={(x) => x.id} name={(x) => x.name} onMove={reorder}
            rowClass={(x) => (x.id === st()!.queue[st()!.current]?.id ? 'q-item current' : 'q-item')} rowTestid="cast-item">{(x) => (
            <>
              <Show when={x().thumb || (x().kind === 'image' && x().file)} fallback={<Icon name={kindIcon(x().kind)} />}>
                <img class="q-thumb" src={`/api/cast/${x().id}/photo${x().thumb ? '?mini' : ''}`} alt="" width="40" height="40" loading="lazy" decoding="async" />
              </Show>
              <span class="q-name">{x().name}</span>
              <IconBtn icon="play" tip={`Tocar ${x().name}`} onClick={() => api.castPlay(x().id, 0).then(load)} />
              <IconBtn icon="close" tip="Tirar da fila" onClick={() => api.castRemove(x().id).then(load)} />
            </>
          )}</SortList>
        </section>
      </Show>

      <section class="card">
        <CardHead title="Enviar mídia" info="Vídeos, músicas e fotos vão para o projetor e tocam no player dele. Links de YouTube abrem no app de YouTube do projetor. Os arquivos são apagados ao sair da fila." />
        <form onSubmit={addLink} class="link-row">
          <label class={sending() ? 'icon-btn attach busy' : 'icon-btn attach'} data-tip="Escolher vídeos, músicas ou fotos">
            <Icon name={sending() ? 'loader' : 'paperclip'} />
            <input ref={file} type="file" multiple accept="video/*,audio/*,image/*,.mkv,.m3u8" aria-label="Escolher vídeos, músicas ou fotos" onChange={send} disabled={!!sending()} data-testid="cast-file" />
          </label>
          <input ref={link} type="url" placeholder="Cole um link ou escolha arquivos" aria-label="Link de mídia" data-testid="cast-link" />
          <button class="primary with-icon" type="submit"><Icon name="play" /> Tocar</button>
        </form>
        <Show when={sending()} fallback={<span class="hint">YouTube, mp4, mp3, m3u8 e fotos.</span>}><span class="hint" role="status">Enviando {sending()}…</span></Show>
      </section>

      <Show when={!guest() && mayTalk()}><TalkCard /></Show>
    </Show>
  )
}
