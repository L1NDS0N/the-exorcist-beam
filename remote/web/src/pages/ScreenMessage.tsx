import { For, Show, createSignal, onCleanup } from 'solid-js'
import { api } from '../lib/api'
import { uploadOwn } from '../lib/ownmedia'
import type { MediaItem } from '../lib/favorites'
import { notify } from '../lib/store'
import { stopPreview } from '../lib/reactions'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { MediaPicker } from '../components/MediaPicker'

const MAX = 500
const ttls: [string, string][] = [['0', 'Até fechar'], ['5', '5 s'], ['10', '10 s'], ['30', '30 s']]
type Pick = { url: string; label: string; file?: Blob }

/** Mensagem na tela do projetor (#57): texto, imagem/meme e som num popup sobre o que estiver passando. */
export function ScreenMessage() {
  const [text, setText] = createSignal('')
  const [ttl, setTtl] = createSignal('10')
  const [big, setBig] = createSignal(true)
  const [style, setStyle] = createSignal<'modal' | 'toast'>('modal')
  const [img, setImg] = createSignal<Pick | null>(null)
  const [snd, setSnd] = createSignal<Pick | null>(null)
  onCleanup(stopPreview)
  // a prévia do seletor some com ele; aqui o item tem o próprio endereço
  const held: string[] = []
  onCleanup(() => held.forEach((u) => URL.revokeObjectURL(u)))
  const hold = (it: MediaItem): Pick => {
    if (!it.file) return { url: it.url, label: it.label }
    const url = URL.createObjectURL(it.file)
    held.push(url)
    return { url, label: it.label, file: it.file }
  }
  const empty = () => !text().trim() && !img() && !snd()
  const send = async () => {
    try {
      stopPreview()
      // a do próprio aparelho só sobe agora: no projetor ela vale 1 minuto
      const where = async (x: Pick | null) => (x?.file ? uploadOwn(x.file) : x?.url)
      await api.screenMessage({ text: text().trim(), image: await where(img()), sound: await where(snd()), ttl: Number(ttl()), big: big(), style: style() })
      notify('Mensagem na tela do projetor')
    } catch (e) { notify((e as Error).message.trim() || 'Não deu para mostrar a mensagem') }
  }
  const close = async () => { try { await api.screenMessageClose() } catch (e) { notify((e as Error).message) } }
  return (
    <>
      <section class="card">
        <CardHead title="Mensagem na tela" icon="chat" info="Aparece como um aviso por cima do que estiver passando no projetor, sem parar o vídeo, com o seu nome. Fecha com OK ou Voltar no controle, sozinha após a duração ou pelo botão Fechar. Uma mensagem nova substitui a anterior. O tipo vale para texto, emoji, meme e som: Janela (modal) é grande no centro; Aviso discreto (toast) aparece pequeno no canto e some sozinho em poucos segundos, sem tirar o controle do app." />
        <textarea rows={3} maxlength={MAX} value={text()} onInput={(e) => setText(e.currentTarget.value)} placeholder="Ex.: O jantar está pronto!" aria-label="Texto da mensagem" data-testid="msg-text" />
        <p class="hint" style={{ 'text-align': 'right' }}>{text().length}/{MAX}</p>
        <div class="form-cols">
          <label class="field">Duração
            <select value={ttl()} onChange={(e) => setTtl(e.currentTarget.value)}>
              <For each={ttls}>{([v, l]) => <option value={v}>{l}</option>}</For>
            </select>
          </label>
          <label class="field">Tipo
            <select value={style()} onChange={(e) => setStyle(e.currentTarget.value as 'modal' | 'toast')} data-testid="msg-style">
              <option value="modal">Janela (modal)</option>
              <option value="toast">Aviso discreto (toast)</option>
            </select>
          </label>
          <label class="check"><input type="checkbox" checked={big()} onChange={(e) => setBig(e.currentTarget.checked)} /> Texto grande</label>
        </div>
        <Show when={img() || snd()}>
          <div class="msg-extras">
            <Show when={img()}>{(i) => (
              <span class="chip"><img src={i().url} alt="" width={32} height={32} /> {i().label}
                <IconBtn icon="close" tip="Tirar a imagem" onClick={() => setImg(null)} /></span>
            )}</Show>
            <Show when={snd()}>{(s) => (
              <span class="chip"><Icon name="volUp" /> {s().label}
                <IconBtn icon="close" tip="Tirar o som" onClick={() => setSnd(null)} /></span>
            )}</Show>
          </div>
        </Show>
        <div class="row">
          <AsyncButton class="primary" run={send} disabled={empty()} testid="msg-send"><Icon name="send" /> Mostrar no projetor</AsyncButton>
          <AsyncButton run={close} testid="msg-close">Fechar</AsyncButton>
        </div>
      </section>
      <section class="card">
        <CardHead title="Imagem ou som" icon="camera" info="Opcional: um emoji, meme, GIF ou som (com favoritos e recentes guardados só neste navegador) vão junto com o texto (ou sozinhos). O som toca no projetor por até 8 s (15 s se for do seu aparelho), em volume moderado. O que vem do seu aparelho não fica gravado no projetor." />
        <MediaPicker own soundAction="Escolher" searchSounds={(q) => api.soundSearch(q).then((r) => r.sounds)}
          onPick={(it) => (it.kind === 'sound' ? setSnd : setImg)(hold(it))} />
      </section>
    </>
  )
}
