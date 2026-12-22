import { Show, createSignal, onCleanup, onSettled } from 'solid-js'
import { api } from '../lib/api'
import { brandColors, extractPalette } from '../lib/palette'
import { now, press, previewEvery, refreshState, setPalette, setShotUrl, shotUrl, state } from '../lib/store'
import { duration } from '../lib/format'
import { Icon } from './Icon'
import { ShotInterval } from './ShotInterval'

async function paletteFrom(url: string) {
  const img = new Image()
  img.src = url
  await img.decode()
  const c = document.createElement('canvas')
  c.width = 32; c.height = 19
  const ctx = c.getContext('2d', { willReadFrequently: true })!
  ctx.drawImage(img, 0, 0, 32, 19)
  return extractPalette(ctx.getImageData(0, 0, 32, 19).data)
}

// O print é um só para o painel todo: trocar de tela reaproveita o último em vez de pedir outro ao projetor.
const [black, setBlack] = createSignal(false)
const [shotAt, setShotAt] = createSignal(0)
let shotWidth = 0
let busy = false

async function takeShot(width: number) {
  if (busy || document.visibilityState !== 'visible') return
  busy = true
  try {
    // "tocando agora" so e consultado junto com o print
    const [r] = await Promise.all([api.preview(width), refreshState({ np: true })])
    const url = URL.createObjectURL(r.blob)
    const old = shotUrl()
    setShotUrl(url)
    if (old) setTimeout(() => URL.revokeObjectURL(old), 5000)
    shotWidth = width
    setShotAt(Date.now())
    setBlack(r.black)
    const pkg = state()?.nowPlaying.package ?? ''
    setPalette(r.black ? (brandColors[pkg] ?? null) : await paletteFrom(url))
  } catch {
    /* projetor fora do ar: mantem o ultimo print */
  } finally {
    busy = false
  }
}

/** Mantém o print em dia enquanto o componente estiver na tela. */
function useShot(width: () => number) {
  const due = () => previewEvery() > 0 && Date.now() - shotAt() >= previewEvery() * 1000
  onSettled(() => {
    if (!shotAt() || shotWidth < width() || due()) takeShot(width())
    else refreshState({ np: true })
  })
  // Um relogio de 1 s decide quando tirar o proximo print (respeita a config ao vivo).
  const timer = window.setInterval(() => { if (due()) takeShot(width()) }, 1000)
  onCleanup(() => clearInterval(timer)) // a URL fica viva: o Espelho reaproveita o ultimo print
}

const np = () => state()?.nowPlaying
const title = () => np()?.title || np()?.app || 'Projetor'
const sub = () => `${np()?.app ?? '—'} · ${np()?.playing ? 'tocando' : 'em primeiro plano'}`

function ShotMeta() {
  return (
    <div class="meta">
      <span><Icon name="camera" /> {shotAt() ? `print há ${duration((now() - shotAt()) / 1000)}` : 'carregando…'}</span>
      <label>{previewEvery() > 0 ? 'a cada' : 'prints'} <ShotInterval /></label>
    </div>
  )
}

const MINI_WIDTH = 320 // miniatura: print em baixa resolucao poupa o projetor e a rede

/** Prévia coadjuvante: miniatura que leva ao Espelho + o que está tocando. */
export function NowMini(p: { onOpen: () => void; interval?: boolean }) {
  useShot(() => MINI_WIDTH)
  return (
    <section class="now-mini glass" aria-label="Tocando agora">
      <button class="thumb" aria-label="Abrir o Espelho" onClick={() => p.onOpen()} data-testid="preview-thumb">
        <Show when={shotUrl()} fallback={<span class="shot sk" />}>
          <img class="shot" src={shotUrl()!} alt={`Tela do projetor: ${title()}`} />
        </Show>
        <span class="thumb-go"><Icon name="cast" /></span>
      </button>
      <div class="now-text">
        <div class="ttl" data-testid="now-title">{title()}</div>
        <div class="muted now-sub">{black() ? 'Conteúdo protegido: o print vem preto' : sub()}</div>
        <Show when={p.interval}><ShotMeta /></Show>
      </div>
    </section>
  )
}

/** Card grande "Tocando agora": print em vidro (usado onde não há vídeo ao vivo). */
export function NowPlaying() {
  let box!: HTMLDivElement
  // largura real do card x densidade da tela, limitada a resolucao do projetor
  useShot(() => Math.min(1024, Math.max(160, (box?.clientWidth || 640) * (window.devicePixelRatio || 1))))

  return (
    <section class="now glass" aria-label="Tocando agora">
      <div ref={box} style={{ position: 'relative' }}>
        <Show when={shotUrl()} fallback={<div class="shot" />}>
          <img class="shot" src={shotUrl()!} alt={`Tela do projetor: ${title()}`} />
        </Show>
        <Show when={black()}>
          <span class="pill" style={{ position: 'absolute', left: '8px', bottom: '8px', background: 'rgba(0,0,0,.6)' }}>
            Conteúdo protegido: o print vem preto
          </span>
        </Show>
      </div>
      <div class="row">
        <div style={{ flex: 1, 'min-width': 0 }}>
          <div class="ttl" data-testid="now-title">{title()}</div>
          <div class="muted" style={{ 'font-size': '12px' }}>{sub()}</div>
        </div>
        <button data-tip="Pausar ou continuar" class="round" aria-label="Pausar ou continuar" onClick={() => press('playpause')}>
          <Icon name="pause" />
        </button>
      </div>
      <ShotMeta />
    </section>
  )
}
