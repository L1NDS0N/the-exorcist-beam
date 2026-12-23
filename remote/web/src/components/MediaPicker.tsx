import { For, Show, createSignal, onCleanup } from 'solid-js'
import { NOTO_CREDIT, NOTO_LICENSE, emojiCats, findEmojis, notoStill, notoUrl } from '../lib/emoji'
import { MEMEGEN_CREDIT, MEMEGEN_LICENSE, fetchMemes, findMemes, memeUrl } from '../lib/memes'
import { MYINSTANTS_CREDIT, MYINSTANTS_URL, previewing, stopPreview, togglePreview } from '../lib/reactions'
import { COMMONS_CREDIT, COMMONS_URL, IMGFLIP_CREDIT, IMGFLIP_URL, fetchCommonsGifs, fetchImgflip, type Pic } from '../lib/moresources'
import { favorites, isFav, markUsed, recentItems, toggleFav, type MediaItem } from '../lib/favorites'
import { useSWR } from '../lib/swr'
import { LazyAnim } from './LazyAnim'
import { Tabs } from './Tabs'
import { Icon } from './Icon'
import { OwnMedia } from './OwnMedia'

export type SoundHit = { title: string; url: string }
type Tab = 'own' | 'fav' | 'recent' | 'emoji' | 'anim' | 'meme' | 'imgflip' | 'gif' | 'som'
type Pick = (it: MediaItem) => unknown

/**
 * Seletor de mídia compartilhado (reações do jogo, mensagem na tela…): Favoritos e Recentes
 * (só no navegador) + as fontes Noto, memegen, Imgflip, Wikimedia e MyInstants.
 */
export function MediaPicker(p: {
  onPick: (it: MediaItem) => unknown
  /** Oferece imagem e áudio do próprio aparelho; o item chega com `file`, ainda por enviar. */
  own?: boolean
  /** Sem ela, só imagens (ex.: foto do perfil): some a aba de sons e os sons salvos. */
  searchSounds?: (q: string) => Promise<SoundHit[]>
  soundAction?: string
}) {
  const [tab, setTab] = createSignal<Tab>(favorites().length ? 'fav' : 'emoji')
  onCleanup(stopPreview)
  const pick: Pick = (it) => { stopPreview(); if (!it.file) markUsed(it); return p.onPick(it) }
  const action = p.soundAction ?? 'Enviar'
  const only = (l: MediaItem[]) => (p.searchSounds ? l : l.filter((i) => i.kind === 'img'))
  return (
    <div class="g-react" data-testid="media-picker">
      <Tabs label="Tipo de mídia" value={tab()} onPick={(t) => { stopPreview(); setTab(() => t) }}
        items={[['fav', '★ Favoritos'], ['recent', 'Recentes'], ...(p.own ? [['own', 'Do meu aparelho'] as [Tab, string]] : []), ['emoji', 'Emojis · Noto'], ['anim', 'Animados · memegen'], ['meme', 'Memes · memegen'], ['imgflip', 'Memes · Imgflip'], ['gif', 'GIFs · Wikimedia'], ...(p.searchSounds ? [['som', 'Sons · MyInstants'] as [Tab, string]] : [])]} />
      <Show when={tab() === 'fav'}><Saved items={only(favorites())} pick={pick} action={action} empty="Toque na ⭐ de um emoji, meme, GIF ou som para guardar aqui." /></Show>
      <Show when={tab() === 'recent'}><Saved items={only(recentItems())} pick={pick} action={action} empty="Os últimos 24 itens que você usar aparecem aqui." /></Show>
      <Show when={tab() === 'own'}><OwnMedia pick={pick} action={action} /></Show>
      <Show when={tab() === 'emoji'}><Emojis pick={pick} /></Show>
      <Show when={tab() === 'anim'}><Memes animated pick={pick} /></Show>
      <Show when={tab() === 'meme'}><Memes animated={false} pick={pick} /></Show>
      <Show when={tab() === 'imgflip'}><Imgflip pick={pick} /></Show>
      <Show when={tab() === 'gif'}><CommonsGifs pick={pick} /></Show>
      <Show when={tab() === 'som' && p.searchSounds}><Sounds search={p.searchSounds!} pick={pick} action={action} /></Show>
    </div>
  )
}

/** Estrela de favorito (só ícone) para qualquer item. */
export function FavBtn(p: { item: MediaItem }) {
  const on = () => isFav(p.item.url)
  const tip = () => (on() ? 'Remover dos favoritos' : 'Favoritar')
  return (
    <button type="button" class={on() ? 'fav-btn on' : 'fav-btn'} data-tip={tip()} aria-label={tip()} aria-pressed={on() ? 'true' : 'false'} data-testid="fav-btn"
      onClick={(e) => { e.stopPropagation(); toggleFav(p.item) }}>{on() ? '★' : '☆'}</button>
  )
}

/** Célula de imagem com a estrela no canto. */
function Cell(p: { item: MediaItem; still: string; anim: string; active?: boolean; size: number; pick: Pick; testid?: string }) {
  return (
    <span class="pick-wrap">
      <button role="option" class="pick" data-tip={p.item.label} aria-label={p.item.label} data-testid={p.testid} onClick={() => p.pick(p.item)}>
        <LazyAnim still={p.still} anim={p.anim} active={p.active} size={p.size} />
      </button>
      <FavBtn item={p.item} />
    </span>
  )
}

function SoundRow(p: { s: MediaItem; pick: Pick; action: string }) {
  const on = () => previewing() === p.s.url
  return (
    <li>
      <button class="g-sound-play" data-tip={on() ? 'Parar a prévia' : 'Ouvir a prévia'} aria-label={on() ? 'Parar a prévia' : 'Ouvir a prévia'}
        onClick={() => togglePreview(p.s.url)}><Icon name={on() ? 'stop' : 'play'} /></button>
      <span class="g-sound-name">{p.s.label}</span>
      <FavBtn item={p.s} />
      <button class="primary" data-testid="sound-send" onClick={() => p.pick(p.s)}>{p.action}</button>
    </li>
  )
}

/** Favoritos/Recentes: imagens em grade e sons em lista com prévia. */
function Saved(p: { items: MediaItem[]; pick: Pick; action: string; empty: string }) {
  const imgs = () => p.items.filter((i) => i.kind === 'img')
  const snds = () => p.items.filter((i) => i.kind === 'sound')
  return (
    <Show when={p.items.length} fallback={<p class="hint">{p.empty}</p>}>
      <Show when={imgs().length}>
        <div class="pick-grid emoji-grid" role="listbox" aria-label="Imagens salvas">
          <For each={imgs()}>{(i) => <Cell item={i} still={i.still ?? i.url} anim={i.url} size={72} pick={p.pick} />}</For>
        </div>
      </Show>
      <Show when={snds().length}>
        <ul class="g-sounds"><For each={snds()}>{(s) => <SoundRow s={s} pick={p.pick} action={p.action} />}</For></ul>
      </Show>
    </Show>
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

const skeleton = () => <div class="pick-grid skeleton"><For each={[1, 2, 3, 4, 5, 6]}>{() => <span class="sk pick" />}</For></div>

function Emojis(p: { pick: Pick }) {
  const [cat, setCat] = createSignal(emojiCats[0])
  const [q, setQ] = createSignal('')
  return (
    <>
      <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="Buscar: risada, fogo, palmas…" aria-label="Buscar emoji" />
      <Show when={!q()}><Tabs sub label="Categoria" value={cat()} onPick={(c) => setCat(() => c)} items={emojiCats.map((c) => [c, c] as [string, string])} /></Show>
      <div class="pick-grid emoji-grid" role="listbox" aria-label="Emojis">
        <More items={findEmojis(q(), cat())} step={40}>{(e) => (
          <Cell item={{ kind: 'img', url: notoUrl(e.cp), label: e.name.split(' ')[0], still: notoStill(e.cp) }} still={notoStill(e.cp)} anim={notoUrl(e.cp)} size={64} pick={p.pick} testid="react-emoji" />
        )}</More>
      </div>
      <p class="hint credit"><a href={NOTO_LICENSE} target="_blank" rel="noreferrer">{NOTO_CREDIT}</a></p>
    </>
  )
}

function Memes(p: { animated: boolean; pick: Pick }) {
  const memes = useSWR('memegen', fetchMemes)
  const [q, setQ] = createSignal('')
  return (
    <>
      <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="cat, doge, drake…" aria-label="Buscar meme" />
      <Show when={memes.data()} fallback={
        <Show when={memes.error()} fallback={skeleton()}><p class="error">Não deu para carregar os memes do memegen.link.</p></Show>}>
        <div class="pick-grid emoji-grid" role="listbox" aria-label="Memes">
          <More items={findMemes(memes.data()!.filter((m) => m.animated === p.animated), q())} step={24}>{(m) => {
            const still = memeUrl(m.id, '', '', 128).replace('.webp', '.jpg')
            return <Cell item={{ kind: 'img', url: memeUrl(m.id, '', '', 256), label: m.name, still }} still={still} anim={memeUrl(m.id, '', '', 128)} active={p.animated} size={80} pick={p.pick} />
          }}</More>
        </div>
      </Show>
      <p class="hint credit"><a href={MEMEGEN_LICENSE} target="_blank" rel="noreferrer">{MEMEGEN_CREDIT}</a></p>
    </>
  )
}

function PicGrid(p: { label: string; data: Pic[] | undefined; error: Error | undefined; pick: Pick; empty: string }) {
  return (
    <Show when={p.data} fallback={<Show when={p.error} fallback={skeleton()}><p class="error">{p.error!.message}</p></Show>}>
      <div class="pick-grid emoji-grid" role="listbox" aria-label={p.label}>
        <More items={p.data!} step={24}>{(m) => <Cell item={{ kind: 'img', url: m.full, label: m.name, still: m.still }} still={m.still} anim={m.anim} size={80} pick={p.pick} />}</More>
      </div>
      <Show when={!p.data!.length}><p class="hint">{p.empty}</p></Show>
    </Show>
  )
}

function Imgflip(p: { pick: Pick }) {
  const res = useSWR('imgflip', fetchImgflip)
  const [q, setQ] = createSignal('')
  const list = () => res.data()?.filter((m) => m.name.toLowerCase().includes(q().trim().toLowerCase()))
  return (
    <>
      <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="drake, distracted, buttons…" aria-label="Buscar no Imgflip" />
      <PicGrid label="Imgflip" data={list()} error={res.error() ?? undefined} pick={p.pick} empty="Nenhum modelo com esse nome." />
      <p class="hint credit"><a href={IMGFLIP_URL} target="_blank" rel="noreferrer">{IMGFLIP_CREDIT}</a></p>
    </>
  )
}

/** Campo de busca com espera de 450 ms antes de consultar. */
function useDebounced() {
  const [q, setQ] = createSignal('')
  const [key, setKey] = createSignal('')
  let t: ReturnType<typeof setTimeout> | undefined
  onCleanup(() => clearTimeout(t))
  const onInput = (v: string) => { setQ(v); clearTimeout(t); t = setTimeout(() => setKey(v.trim()), 450) }
  return { q, key, onInput }
}

function CommonsGifs(p: { pick: Pick }) {
  const d = useDebounced()
  return (
    <>
      <input value={d.q()} placeholder="Buscar GIF: cat, dance, fire…" aria-label="Buscar GIF" onInput={(e) => d.onInput(e.currentTarget.value)} />
      <Show when={{ q: d.key() }} keyed>{(k) => {
        const res = useSWR(`commons:${k.q}`, () => fetchCommonsGifs(k.q))
        return <PicGrid label="GIFs" data={res.data()} error={res.error() ?? undefined} pick={p.pick} empty="Nenhum GIF com esse nome." />
      }}</Show>
      <p class="hint credit"><a href={COMMONS_URL} target="_blank" rel="noreferrer">{COMMONS_CREDIT}</a></p>
    </>
  )
}

function Sounds(p: { search: (q: string) => Promise<SoundHit[]>; pick: Pick; action: string }) {
  const d = useDebounced()
  return (
    <>
      <input value={d.q()} placeholder="Buscar som: bruh, ratinho, faustão…" aria-label="Buscar som" data-testid="sound-search" onInput={(e) => d.onInput(e.currentTarget.value)} />
      <Show when={{ q: d.key() }} keyed>{(k) => {
        const res = useSWR(`sons:${k.q}`, () => p.search(k.q))
        return (
          <Show when={res.data()} fallback={
            <Show when={res.error()} fallback={<ul class="g-sounds skeleton" aria-busy="true"><For each={[1, 2, 3, 4, 5]}>{() => <li class="sk sk-line" />}</For></ul>}>
              <p class="error">{res.error()!.message.trim() || 'MyInstants fora do ar'}</p>
            </Show>}>
            <ul class="g-sounds" data-testid="sound-list">
              <For each={res.data()} fallback={<li class="hint">Nenhum som com esse nome.</li>}>{(s) => <SoundRow s={{ kind: 'sound', url: s.url, label: s.title }} pick={p.pick} action={p.action} />}</For>
            </ul>
          </Show>
        )
      }}</Show>
      <p class="hint credit"><a href={MYINSTANTS_URL} target="_blank" rel="noreferrer">{MYINSTANTS_CREDIT}</a></p>
    </>
  )
}
