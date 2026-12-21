import { Show, createSignal, onCleanup } from 'solid-js'
import { AnnexBReader, codecFromSps } from '../lib/h264'
import { notify, press, setShotUrl, shotUrl } from '../lib/store'
import { api } from '../lib/api'
import { NowPlaying } from '../components/NowPlaying'
import { Icon } from '../components/Icon'

type Q = 'baixa' | 'media' | 'alta'
const supported = typeof window !== 'undefined' && 'VideoDecoder' in window

/** Espelho ao vivo: H.264 do projetor -> WebCodecs -> canvas. Toque/arraste controla a tela. */
export function Mirror() {
  const [live, setLive] = createSignal(false) // so transmite quando o usuario pede
  const [q, setQ] = createSignal<Q>((localStorage.getItem('hy300.mirrorQ') as Q) || 'media')
  const [fps, setFps] = createSignal(0)
  const [kbps, setKbps] = createSignal(0)
  const [status, setStatus] = createSignal('conectando…')
  let canvas!: HTMLCanvasElement
  let abort: AbortController | null = null
  let stopped = false

  const start = async () => {
    abort?.abort()
    const ac = new AbortController()
    abort = ac
    const ctx = canvas.getContext('2d')!
    let frames = 0, bytes = 0, configured = '', ts = 0, waitingKey = true
    const tick = setInterval(() => { setFps(frames); setKbps(Math.round((bytes * 8) / 1000)); frames = 0; bytes = 0 }, 1000)
    let hw: HardwareAcceleration = 'prefer-hardware'
    let errors = 0
    // o decodificador fecha sozinho quando da erro: recria, espera o proximo quadro-chave e,
    // se o hardware falhar, tenta por software
    const make = () => new VideoDecoder({
      output: (f) => {
        if (canvas.width !== f.displayWidth) { canvas.width = f.displayWidth; canvas.height = f.displayHeight }
        ctx.drawImage(f, 0, 0)
        f.close()
        frames++
        errors = 0
      },
      error: (e) => {
        errors++
        if (hw === 'prefer-hardware') hw = 'no-preference'
        setStatus(errors > 3 ? `erro no decodificador: ${e.message}` : '')
        configured = ''; waitingKey = true
      },
    })
    let dec = make()
    const reader = new AnnexBReader()
    let idle: number | undefined
    const feed = (fr: { data: Uint8Array; key: boolean }) => {
      if (dec.state === 'closed') { dec = make(); configured = ''; waitingKey = true }
      if (fr.key && reader.sps) {
        const codec = codecFromSps(reader.sps)
        if (codec !== configured) {
          dec.configure({ codec, optimizeForLatency: true, hardwareAcceleration: hw })
          configured = codec
        }
        waitingKey = false
      }
      if (waitingKey || !configured) return
      if (dec.decodeQueueSize > 8) { waitingKey = true; return } // atrasou: pula ate o proximo quadro-chave
      dec.decode(new EncodedVideoChunk({ type: fr.key ? 'key' : 'delta', timestamp: (ts += 33_333), data: fr.data }))
    }
    try {
      const r = await fetch(`/api/mirror?q=${q()}`, { signal: ac.signal })
      if (!r.ok || !r.body) throw new Error(`HTTP ${r.status}`)
      setStatus('')
      const rd = r.body.getReader()
      for (;;) {
        const { value, done } = await rd.read()
        if (done) break
        bytes += value.length
        clearTimeout(idle)
        idle = window.setTimeout(() => reader.flush().forEach(feed), 50) // tela parada: entrega o quadro retido
        reader.push(value).forEach(feed)
      }
    } catch (e) {
      if (!ac.signal.aborted) setStatus(`conexão caiu (${(e as Error).message}); reconectando…`)
    } finally {
      clearInterval(tick)
      clearTimeout(idle)
      if (dec.state !== 'closed') dec.close()
    }
    if (!ac.signal.aborted && !stopped && live()) setTimeout(start, 1500)
  }

  const stop = () => { abort?.abort(); abort = null; setLive(false); setFps(0); setKbps(0) }
  const goLive = () => { stopped = false; setStatus("conectando…"); setLive(true); setTimeout(start, 0) } // setTimeout: espera o canvas aparecer
  onCleanup(() => { stopped = true; abort?.abort() })
  // sem print ainda (abriu direto no Espelho): busca um so, para o fundo congelado
  if (!shotUrl()) api.preview(640).then((r) => setShotUrl(URL.createObjectURL(r.blob))).catch(() => {})

  const changeQ = (v: Q) => { setQ(v); localStorage.setItem('hy300.mirrorQ', v); if (live()) start() }

  // Entradas de toque/mouse na tela espelhada (desligado = so assistir, sem clicar sem querer)
  const [touch, setTouchRaw] = createSignal(localStorage.getItem('hy300.mirrorTouch') !== '0')
  const setTouch = (v: boolean) => { localStorage.setItem('hy300.mirrorTouch', v ? '1' : '0'); setTouchRaw(v); notify(v ? 'Toque na tela ligado' : 'Toque na tela desligado: só assistir') }

  // toque = tap; arrastar = swipe (coordenadas relativas ao video)
  let sx = 0, sy = 0, st = 0
  const rel = (e: PointerEvent) => {
    const r = canvas.getBoundingClientRect()
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height }
  }
  const down = (e: PointerEvent) => {
    if (!touch()) return
    const p = rel(e); sx = p.x; sy = p.y; st = performance.now() }
  const up = async (e: PointerEvent) => {
    if (!touch() || !st) return
    const p = rel(e)
    const moved = Math.hypot(p.x - sx, p.y - sy) > 0.02
    const body = moved
      ? { x: sx, y: sy, x2: p.x, y2: p.y, swipe: true, ms: Math.round(performance.now() - st) }
      : { x: p.x, y: p.y }
    const r = await fetch('/api/input/tap', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).catch(() => null)
    st = 0
    if (!r?.ok) notify('Não deu para tocar na tela')
  }

  return (
    <Show when={supported} fallback={
      <>
        <div class="card">
          <h2><Icon name="cast" /> Espelho ao vivo</h2>
          <p class="muted" style={{ margin: 0, 'font-size': '13px' }}>
            {location.protocol === 'https:' ? 'Este navegador não decodifica vídeo (WebCodecs). Use Chrome, Edge ou Safari recente.'
              : 'O vídeo ao vivo precisa de conexão segura. Abra o painel por https://.'}
          </p>
        </div>
        <NowPlaying />
      </>
    }>
      <Show when={live()} fallback={
        <>
          <button class="frozen" onClick={goLive} data-testid="mirror-start" aria-label="Ver a tela ao vivo">
            <Show when={shotUrl()} fallback={<div class="shot" />}><img src={shotUrl()!} alt="" /></Show>
            <span class="play"><Icon name="cast" /> Toque para ver ao vivo</span>
          </button>
          <p class="hint" style={{ margin: 0 }}>Nada é transmitido até você tocar. Ao sair desta aba, a transmissão para.</p>
        </>
      }>
      <section class="mirror glass">
        <canvas ref={canvas} width="1024" height="600" data-testid="mirror-canvas" class={touch() ? undefined : 'no-touch'} aria-label="Tela do projetor ao vivo; toque para clicar, arraste para deslizar"
          onPointerDown={down} onPointerUp={up} />
        <Show when={status()}><span class="pill mirror-status">{status()}</span></Show>
      </section>
      <div class="mirror-bar">
        <div class="seg" style={{ 'grid-template-columns': 'repeat(3, 1fr)', flex: 1 }} role="group" aria-label="Qualidade">
          <button aria-pressed={String(q() === 'baixa') as 'true' | 'false'} onClick={() => changeQ('baixa')}>Leve</button>
          <button aria-pressed={String(q() === 'media') as 'true' | 'false'} onClick={() => changeQ('media')}>Normal</button>
          <button aria-pressed={String(q() === 'alta') as 'true' | 'false'} onClick={() => changeQ('alta')}>Nítida</button>
        </div>
        <button class="touch-toggle" aria-pressed={String(touch()) as 'true' | 'false'} data-testid="mirror-touch" title="Toque/mouse na tela" aria-label="Toque e mouse na tela espelhada" onClick={() => setTouch(!touch())}><Icon name="finger" /></button>
        <button onClick={stop} style={{ padding: '8px 14px' }}>Parar</button>
        <span class="muted" data-testid="mirror-stats" style={{ 'font-size': '12px', 'white-space': 'nowrap' }}>{fps()} fps · {kbps()} kbps</span>
      </div>
      <div class="keys" style={{ 'grid-template-columns': 'repeat(4, minmax(0, 1fr))' }}>
        <button aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
        <button aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
        <button aria-label="Menu" onClick={() => press('menu')}><Icon name="menu" /></button>
        <button aria-label="Pausar" onClick={() => press('playpause')}><Icon name="pause" /></button>
      </div>
      </Show>
    </Show>
  )
}
