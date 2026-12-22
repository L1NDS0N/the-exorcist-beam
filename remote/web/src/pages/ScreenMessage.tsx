import { For, Show, createSignal, onCleanup } from 'solid-js'
import { api } from '../lib/api'
import { notify } from '../lib/store'
import { useSWR } from '../lib/swr'
import { MYINSTANTS_CREDIT, MYINSTANTS_URL, previewing, stopPreview, togglePreview } from '../lib/reactions'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { IconBtn } from '../components/IconBtn'
import { Tabs } from '../components/Tabs'
import { Emojis, Memes } from '../components/games/ReactPicker'

const MAX = 500
const ttls: [string, string][] = [['0', 'Até fechar'], ['5', '5 s'], ['10', '10 s'], ['30', '30 s']]
type Pick = { url: string; label: string }

/** Mensagem na tela do projetor (#57): texto, imagem/meme e som num popup sobre o que estiver passando. */
export function ScreenMessage() {
  const [text, setText] = createSignal('')
  const [ttl, setTtl] = createSignal('10')
  const [big, setBig] = createSignal(true)
  const [style, setStyle] = createSignal<'modal' | 'toast'>('modal')
  const [img, setImg] = createSignal<Pick | null>(null)
  const [snd, setSnd] = createSignal<Pick | null>(null)
  const [tab, setTab] = createSignal<'emoji' | 'meme' | 'som'>('emoji')
  onCleanup(stopPreview)
  const empty = () => !text().trim() && !img() && !snd()
  const send = async () => {
    try {
      stopPreview()
      await api.screenMessage({ text: text().trim(), image: img()?.url, sound: snd()?.url, ttl: Number(ttl()), big: big(), style: style() })
      notify('Mensagem na tela do projetor')
    } catch (e) { notify((e as Error).message.trim() || 'Não deu para mostrar a mensagem') }
  }
  const close = async () => { try { await api.screenMessageClose() } catch (e) { notify((e as Error).message) } }
  return (
    <>
      <section class="card">
        <CardHead title="Mensagem na tela" icon="chat" info="Aparece como um aviso por cima do que estiver passando no projetor, sem parar o vídeo, com o seu nome. Fecha com OK ou Voltar no controle, sozinha após a duração ou pelo botão Fechar. Uma mensagem nova substitui a anterior. O tipo vale para texto, emoji, meme e som: Janela (modal) é grande no centro; Aviso discreto (toast) aparece pequeno no canto e some sozinho em poucos segundos, sem tirar o controle do app." />
        <textarea rows={3} maxlength={MAX} value={text()} onInput={(e) => setText(e.currentTarget.value)} placeholder="Ex.: O jantar está pronto!" aria-label="Texto da mensagem" data-testid="msg-text" />
        <p class="hint" style={{ margin: 0, 'text-align': 'right' }}>{text().length}/{MAX}</p>
        <div class="form-cols">
          <label>Duração
            <select value={ttl()} onChange={(e) => setTtl(e.currentTarget.value)}>
              <For each={ttls}>{([v, l]) => <option value={v}>{l}</option>}</For>
            </select>
          </label>
          <label>Tipo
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
        <div class="msg-row">
          <AsyncButton class="primary" run={send} disabled={empty()} testid="msg-send"><Icon name="send" /> Mostrar no projetor</AsyncButton>
          <AsyncButton run={close} testid="msg-close">Fechar</AsyncButton>
        </div>
      </section>
      <section class="card">
        <CardHead title="Imagem ou som" icon="camera" info="Opcional: um emoji animado, um meme ou um som do MyInstants vão junto com o texto (ou sozinhos). O som toca no projetor por até 8 s, em volume moderado." />
        <Tabs label="Tipo" value={tab()} onPick={(t) => { stopPreview(); setTab(() => t) }} items={[['emoji', 'Emojis'], ['meme', 'Memes'], ['som', 'Sons']]} />
        <div class="g-react">
          <Show when={tab() === 'emoji'}><Emojis pick={(url, label) => setImg({ url, label })} /></Show>
          <Show when={tab() === 'meme'}><Memes pick={(url, label) => setImg({ url, label })} /></Show>
          <Show when={tab() === 'som'}><Sounds pick={(url, label) => setSnd({ url, label })} /></Show>
        </div>
      </section>
    </>
  )
}

function Sounds(p: { pick: (url: string, label: string) => void }) {
  const [q, setQ] = createSignal('')
  const [key, setKey] = createSignal('')
  let t: ReturnType<typeof setTimeout> | undefined
  onCleanup(() => clearTimeout(t))
  return (
    <>
      <input value={q()} placeholder="Buscar som: bruh, ratinho, faustão…" aria-label="Buscar som"
        onInput={(e) => { setQ(e.currentTarget.value); clearTimeout(t); t = setTimeout(() => setKey(q().trim()), 450) }} />
      <Show when={key()}>
        <Show when={{ q: key() }} keyed>{(k) => <SoundList q={k.q} pick={p.pick} />}</Show>
      </Show>
      <p class="hint credit"><a href={MYINSTANTS_URL} target="_blank" rel="noreferrer">{MYINSTANTS_CREDIT}</a></p>
    </>
  )
}

function SoundList(p: { q: string; pick: (url: string, label: string) => void }) {
  const res = useSWR(`sons:${p.q}`, () => api.soundSearch(p.q).then((r) => r.sounds))
  return (
    <Show when={res.data()} fallback={
      <Show when={res.error()} fallback={<ul class="g-sounds skeleton" aria-busy="true"><For each={[1, 2, 3, 4, 5]}>{() => <li class="sk sk-line" />}</For></ul>}>
        <p class="error">{res.error()!.message.trim() || 'MyInstants fora do ar'}</p>
      </Show>}>
      <ul class="g-sounds">
        <For each={res.data()} fallback={<li class="hint">Nenhum som com esse nome.</li>}>{(s) => (
          <li>
            <IconBtn icon={previewing() === s.url ? 'stop' : 'play'} tip={previewing() === s.url ? 'Parar a prévia' : 'Ouvir a prévia'} onClick={() => togglePreview(s.url)} />
            <span class="g-sound-name">{s.title}</span>
            <button onClick={() => { stopPreview(); p.pick(s.url, s.title) }}>Escolher</button>
          </li>
        )}</For>
      </ul>
    </Show>
  )
}
