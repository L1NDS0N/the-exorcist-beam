import { For, Show, createSignal, onCleanup } from 'solid-js'
import { NOTO_CREDIT, NOTO_LICENSE, emojiCats, findEmojis, notoStill, notoUrl } from '../../lib/emoji'
import { MEMEGEN_CREDIT, MEMEGEN_LICENSE, fetchMemes, findMemes, memeUrl } from '../../lib/memes'
import { MYINSTANTS_CREDIT, MYINSTANTS_URL, previewing, stopPreview, togglePreview } from '../../lib/reactions'
import { gamesApi } from '../../lib/games'
import type { RoomLink } from '../../lib/room'
import { useSWR } from '../../lib/swr'
import { LazyAnim } from '../LazyAnim'
import { Sheet } from '../Sheet'
import { Tabs } from '../Tabs'
import { Icon } from '../Icon'

type Tab = 'emoji' | 'meme' | 'som'

/** Gaveta de reações (#68): as mesmas fontes do avatar + sons do MyInstants com prévia. */
export function ReactPicker(p: { link: RoomLink; onClose: () => void }) {
  const [tab, setTab] = createSignal<Tab>('emoji')
  const close = () => { stopPreview(); p.onClose() }
  onCleanup(stopPreview)
  const img = (url: string, label: string) => { p.link.send({ type: 'react', kind: 'img', url, label }); close() }
  return (
    <Sheet title="Reagir no telão" onClose={close}>
      <div class="g-react" data-testid="react-picker">
        <Tabs label="Tipo de reação" value={tab()} onPick={(t) => { stopPreview(); setTab(() => t) }}
          items={[['emoji', 'Emojis'], ['meme', 'Memes'], ['som', 'Sons']]} />
        <Show when={tab() === 'emoji'}><Emojis pick={img} /></Show>
        <Show when={tab() === 'meme'}><Memes pick={img} /></Show>
        <Show when={tab() === 'som'}><Sounds link={p.link} done={close} /></Show>
      </div>
    </Sheet>
  )
}

function More<T>(p: { items: T[]; step: number; children: (it: T) => unknown }) {
  const [n, setN] = createSignal(p.step)
  return (
    <>
      <For each={p.items.slice(0, n())}>{(it) => p.children(it) as never}</For>
      <Show when={p.items.length > n()}><button class="pick-more-btn" onClick={() => setN((v) => v + p.step)}>Mais</button></Show>
    </>
  )
}

export function Emojis(p: { pick: (url: string, label: string) => void }) {
  const [cat, setCat] = createSignal(emojiCats[0])
  const [q, setQ] = createSignal('')
  return (
    <>
      <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="Buscar: risada, fogo, palmas…" aria-label="Buscar emoji" />
      <Show when={!q()}><Tabs sub label="Categoria" value={cat()} onPick={(c) => setCat(() => c)} items={emojiCats.map((c) => [c, c] as [string, string])} /></Show>
      <div class="pick-grid emoji-grid" role="listbox" aria-label="Emojis">
        <More items={findEmojis(q(), cat())} step={40}>{(e) => (
          <button role="option" class="pick" data-tip={e.name.split(' ')[0]} aria-label={e.name} data-testid="react-emoji" onClick={() => p.pick(notoUrl(e.cp), e.name.split(' ')[0])}>
            <LazyAnim still={notoStill(e.cp)} anim={notoUrl(e.cp)} size={64} />
          </button>
        )}</More>
      </div>
      <p class="hint credit"><a href={NOTO_LICENSE} target="_blank" rel="noreferrer">{NOTO_CREDIT}</a></p>
    </>
  )
}

export function Memes(p: { pick: (url: string, label: string) => void }) {
  const memes = useSWR('memegen', fetchMemes)
  const [q, setQ] = createSignal('')
  return (
    <>
      <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="cat, doge, drake…" aria-label="Buscar meme" />
      <Show when={memes.data()} fallback={
        <Show when={memes.error()} fallback={<div class="pick-grid skeleton"><For each={[1, 2, 3, 4, 5, 6]}>{() => <span class="sk pick" />}</For></div>}>
          <p class="error">Não deu para carregar os memes do memegen.link.</p>
        </Show>}>
        <div class="pick-grid emoji-grid" role="listbox" aria-label="Memes">
          <More items={findMemes(memes.data()!, q())} step={24}>{(m) => (
            <button role="option" class="pick" data-tip={m.name} aria-label={m.name} onClick={() => p.pick(memeUrl(m.id, '', '', 256), m.name)}>
              <LazyAnim still={memeUrl(m.id, '', '', 128).replace('.webp', '.jpg')} anim={memeUrl(m.id, '', '', 128)} size={80} />
            </button>
          )}</More>
        </div>
      </Show>
      <p class="hint credit"><a href={MEMEGEN_LICENSE} target="_blank" rel="noreferrer">{MEMEGEN_CREDIT}</a></p>
    </>
  )
}

/** Sons do MyInstants: busca no agente (cache curto), ouve a prévia aqui e manda ao telão. */
function Sounds(p: { link: RoomLink; done: () => void }) {
  const code = p.link.state()!.code
  const [q, setQ] = createSignal('')
  const [key, setKey] = createSignal('')
  let t: ReturnType<typeof setTimeout> | undefined
  onCleanup(() => clearTimeout(t))
  return (
    <>
      <input value={q()} placeholder="Buscar som: bruh, ratinho, faustão…" aria-label="Buscar som" data-testid="sound-search"
        onInput={(e) => { setQ(e.currentTarget.value); clearTimeout(t); t = setTimeout(() => setKey(q().trim()), 450) }} />
      <Show when={{ q: key() }} keyed>{(k) => <SoundList code={code} q={k.q} link={p.link} done={p.done} />}</Show>
      <p class="hint credit"><a href={MYINSTANTS_URL} target="_blank" rel="noreferrer">{MYINSTANTS_CREDIT}</a></p>
    </>
  )
}

function SoundList(p: { code: string; q: string; link: RoomLink; done: () => void }) {
  const res = useSWR(`sons:${p.q}`, () => gamesApi.sounds(p.code, p.q).then((r) => r.sounds))
  const send = (url: string, label: string) => { p.link.send({ type: 'react', kind: 'sound', url, label }); p.done() }
  return (
    <Show when={res.data()} fallback={
      <Show when={res.error()} fallback={<ul class="g-sounds skeleton" aria-busy="true"><For each={[1, 2, 3, 4, 5]}>{() => <li class="sk sk-line" />}</For></ul>}>
        <p class="error">{res.error()!.message.trim() || 'MyInstants fora do ar'}</p>
      </Show>}>
      <ul class="g-sounds" data-testid="sound-list">
        <For each={res.data()} fallback={<li class="hint">Nenhum som com esse nome.</li>}>{(s) => (
          <li>
            <button class="g-sound-play" data-tip={previewing() === s.url ? 'Parar a prévia' : 'Ouvir a prévia'} aria-label={previewing() === s.url ? 'Parar a prévia' : 'Ouvir a prévia'}
              onClick={() => togglePreview(s.url)}><Icon name={previewing() === s.url ? 'stop' : 'play'} /></button>
            <span class="g-sound-name">{s.title}</span>
            <button class="primary" data-testid="sound-send" onClick={() => send(s.url, s.title)}>Enviar</button>
          </li>
        )}</For>
      </ul>
    </Show>
  )
}
