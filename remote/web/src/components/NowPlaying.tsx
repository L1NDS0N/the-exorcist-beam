import { Show, createSignal, onCleanup, onSettled } from 'solid-js'
import { api } from '../lib/api'
import { brandColors, extractPalette } from '../lib/palette'
import { now, press, previewEvery, setPalette, state } from '../lib/store'
import { duration } from '../lib/format'
import { Icon } from './Icon'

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

/** Card "Tocando agora": print periodico em vidro + cores para o fundo ambiente. */
export function NowPlaying() {
  const [src, setSrc] = createSignal<string | null>(null)
  const [black, setBlack] = createSignal(false)
  const [shotAt, setShotAt] = createSignal(0)
  let busy = false
  let box!: HTMLDivElement
  // largura real do card x densidade da tela, limitada a resolucao do projetor
  const wantedWidth = () => Math.min(1024, Math.max(160, (box?.clientWidth || 640) * (window.devicePixelRatio || 1)))

  const load = async () => {
    if (busy || document.visibilityState !== 'visible') return
    busy = true
    try {
      const r = await api.preview(wantedWidth())
      const url = URL.createObjectURL(r.blob)
      const old = src()
      setSrc(url)
      if (old) URL.revokeObjectURL(old)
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

  onSettled(() => { load() })
  // Um relogio de 1 s decide quando tirar o proximo print (respeita a config ao vivo).
  const timer = window.setInterval(() => {
    const every = previewEvery()
    if (every > 0 && Date.now() - shotAt() >= every * 1000) load()
  }, 1000)
  onCleanup(() => { clearInterval(timer); const s = src(); if (s) URL.revokeObjectURL(s) })

  const np = () => state()?.nowPlaying
  const title = () => np()?.title || np()?.app || 'Projetor'
  const sub = () => `${np()?.app ?? '—'} · ${np()?.playing ? 'tocando' : 'em primeiro plano'}`

  return (
    <section class="now glass" aria-label="Tocando agora">
      <div ref={box} style={{ position: 'relative' }}>
        <Show when={src()} fallback={<div class="shot" />}>
          <img class="shot" src={src()!} alt={`Tela do projetor: ${title()}`} />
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
        <button class="round" aria-label="Pausar ou continuar" onClick={() => press('playpause')}>
          <Icon name="pause" />
        </button>
      </div>
      <div class="meta">
        <span><Icon name="camera" /> {shotAt() ? `print há ${duration((now() - shotAt()) / 1000)}` : 'carregando…'}</span>
        <span>{previewEvery() > 0 ? `a cada ${duration(previewEvery())}` : 'prints desligados'}</span>
      </div>
    </section>
  )
}
