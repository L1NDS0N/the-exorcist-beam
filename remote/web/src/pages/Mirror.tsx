import { Show, createSignal, onCleanup } from 'solid-js'
import { AnnexBReader, codecFromSps } from '../lib/h264'
import { notify, press, setShotUrl, shotUrl } from '../lib/store'
import { api } from '../lib/api'
import { NowPlaying } from '../components/NowPlaying'
import { Icon } from '../components/Icon'
import { createMouseSender, mirrorKey } from '../lib/mouse'

type Q = 'baixa' | 'media' | 'alta'
const supported = typeof window !== 'undefined' && 'VideoDecoder' in window

/** Espelho ao vivo: H.264 do projetor -> WebCodecs -> canvas. Toque/arraste controla a tela. */
export function Mirror() {
  const [live, setLive] = createSignal(false) // so transmite quando o usuario pede
  const [q, setQ] = createSignal<Q>((localStorage.getItem('hy300.mirrorQ') as Q) || 'media')
  const [fps, setFps] = createSignal(0)
  const [maxFps, setMaxFps] = createSignal(Number(localStorage.getItem('hy300.mirrorFps')) || 30)
  const pickFps = (n: number) => { setMaxFps(n); localStorage.setItem('hy300.mirrorFps', String(n)) }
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
    let latest: VideoFrame | null = null
    let lastDraw = 0
    let raf = 0
    const paint = (t: number) => {
      raf = requestAnimationFrame(paint)
      if (!latest || t - lastDraw < 1000 / maxFps() - 2) return
      lastDraw = t
      const f = latest; latest = null
      if (canvas.width !== f.displayWidth) { canvas.width = f.displayWidth; canvas.height = f.displayHeight }
      ctx.drawImage(f, 0, 0)
      f.close()
      frames++
    }
    raf = requestAnimationFrame(paint)
    const make = () => new VideoDecoder({
      // teto de FPS: guarda so o quadro mais recente e desenha no ritmo escolhido (descarta o resto)
      output: (f) => {
        errors = 0
        latest?.close()
        latest = f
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
      if (dec.decodeQueueSize > 3) { waitingKey = true; return } // atrasou: pula ate o proximo quadro-chave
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
      cancelAnimationFrame(raf)
      ;(latest as VideoFrame | null)?.close(); latest = null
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

  // Modo mouse: seta do Android, movimento relativo (pointer lock). Modo toque: toque = tap.
  const [ptr, setPtrRaw] = createSignal<'touch' | 'mouse'>(localStorage.getItem('hy300.mirrorPtr') === 'mouse' ? 'mouse' : 'touch')
  const setPtr = (v: 'touch' | 'mouse') => { localStorage.setItem('hy300.mirrorPtr', v); setPtrRaw(v); if (v === 'touch' && document.pointerLockElement) document.exitPointerLock() }
  const [locked, setLocked] = createSignal(false)
  const [focused, setFocused] = createSignal(false)
  const mouse = createMouseSender()
  const onLock = () => setLocked(document.pointerLockElement === canvas)
  document.addEventListener('pointerlockchange', onLock)
  onCleanup(() => { document.removeEventListener('pointerlockchange', onLock); if (document.pointerLockElement) document.exitPointerLock() })
  const scale = () => (canvas.width || 1024) / (canvas.getBoundingClientRect().width || 1)
  const mDown = (e: PointerEvent) => {
    e.preventDefault()
    canvas.parentElement?.focus()
    if (!locked()) { canvas.requestPointerLock?.(); return } // primeiro clique so captura o mouse
    mouse.click(e.button === 2 ? 'right' : e.button === 1 ? 'middle' : 'left')
  }
  const mMove = (e: PointerEvent) => { if (locked()) mouse.move(e.movementX * scale(), e.movementY * scale()) }
  const mWheel = (e: WheelEvent) => { if (ptr() !== 'mouse' || !touch()) return; e.preventDefault(); mouse.scroll(e.deltaY > 0 ? -1 : 1) }

  // Teclado: com o espelho focado, cada tecla vai na hora (em ordem)
  let typing = Promise.resolve()
  const onKey = (e: KeyboardEvent) => {
    const a = mirrorKey(e)
    if (!a) return
    e.preventDefault(); e.stopPropagation()
    typing = typing.then(() => ('key' in a ? api.key(a.key) : api.text(a.text))).catch(() => notify('Não deu para digitar no projetor'))
  }

  // toque = tap; arrastar = swipe (coordenadas relativas ao video)
  let sx = 0, sy = 0, st = 0
  const rel = (e: PointerEvent) => {
    const r = canvas.getBoundingClientRect()
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height }
  }
  const down = (e: PointerEvent) => {
    if (!touch()) return
    if (ptr() === 'mouse') return mDown(e)
    const p = rel(e); sx = p.x; sy = p.y; st = performance.now() }
  const up = async (e: PointerEvent) => {
    if (!touch() || ptr() === 'mouse' || !st) return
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
      <section class="mirror glass" tabindex="0" data-testid="mirror-view" aria-label="Espelho: digite para enviar ao projetor"
        onKeyDown={onKey} onFocus={() => setFocused(true)} onBlur={() => setFocused(false)}>
        <canvas ref={canvas} style={ptr() === 'mouse' && touch() ? { cursor: 'none' } : undefined} onPointerMove={(e) => ptr() === 'mouse' && touch() && mMove(e)} onWheel={mWheel} onContextMenu={(e) => e.preventDefault()} width="1024" height="600" data-testid="mirror-canvas" class={touch() ? undefined : 'no-touch'} aria-label="Tela do projetor ao vivo; toque para clicar, arraste para deslizar"
          onPointerDown={down} onPointerUp={up} />
        <Show when={status()}><span class="pill mirror-status">{status()}</span></Show>
        <Show when={focused() || locked()}>
          <span class="pill mirror-hint" data-testid="mirror-hint">⌨ Digite para enviar ao projetor{locked() ? ' · Esc solta o mouse' : ''}</span>
        </Show>
      </section>
      <div class="mirror-bar">
        <div class="seg" style={{ 'grid-template-columns': 'repeat(3, 1fr)', flex: 1 }} role="group" aria-label="Qualidade">
          <button data-tip="Mais rápido, menos detalhe" aria-pressed={String(q() === 'baixa') as 'true' | 'false'} onClick={() => changeQ('baixa')}>Leve</button>
          <button data-tip="Equilíbrio entre rapidez e detalhe" aria-pressed={String(q() === 'media') as 'true' | 'false'} onClick={() => changeQ('media')}>Normal</button>
          <button data-tip="Mais detalhe, pode atrasar" aria-pressed={String(q() === 'alta') as 'true' | 'false'} onClick={() => changeQ('alta')}>Nítida</button>
        </div>
        <div class="seg" style={{ 'grid-template-columns': 'repeat(3, 1fr)', flex: '0 0 150px' }} role="group" aria-label="Teto de FPS">
          {[15, 30, 60].map((n) => (
            <button aria-pressed={String(maxFps() === n) as 'true' | 'false'} onClick={() => pickFps(n)} data-tip={`Desenhar no máximo ${n} quadros por segundo`}>{n}</button>
          ))}
        </div>
        <div class="seg" style={{ 'grid-template-columns': 'repeat(2, 1fr)', flex: '0 0 130px' }} role="group" aria-label="Modo do ponteiro">
          <button data-testid="mirror-mode-touch" data-tip="Clique vira toque na tela" aria-pressed={String(ptr() === 'touch') as 'true' | 'false'} onClick={() => setPtr('touch')}>Toque</button>
          <button data-testid="mirror-mode-mouse" data-tip="Modo mouse: seta do Android; direito = voltar, roda = rolar" aria-pressed={String(ptr() === 'mouse') as 'true' | 'false'} onClick={() => setPtr('mouse')}>Mouse</button>
        </div>
        <button class="touch-toggle" aria-pressed={String(touch()) as 'true' | 'false'} data-testid="mirror-touch" data-tip="Toque e mouse na tela espelhada" aria-label="Toque e mouse na tela espelhada" onClick={() => setTouch(!touch())}><Icon name="finger" /></button>
        <button onClick={stop} style={{ padding: '8px 14px' }}>Parar</button>
        <span class="muted" data-testid="mirror-stats" style={{ 'font-size': '12px', 'white-space': 'nowrap' }}>{fps()} fps · {kbps()} kbps</span>
      </div>
      <div class="keys" style={{ 'grid-template-columns': 'repeat(4, minmax(0, 1fr))' }}>
        <button data-tip="Voltar" aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
        <button data-tip="Home" aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
        <button data-tip="Menu" aria-label="Menu" onClick={() => press('menu')}><Icon name="menu" /></button>
        <button data-tip="Pausar" aria-label="Pausar" onClick={() => press('playpause')}><Icon name="pause" /></button>
      </div>
      </Show>
    </Show>
  )
}
