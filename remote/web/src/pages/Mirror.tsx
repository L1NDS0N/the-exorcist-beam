import { Show, createSignal, onCleanup } from 'solid-js'
import { AnnexBReader, codecFromSps } from '../lib/h264'
import { notify, press, setShotUrl, shotUrl } from '../lib/store'
import { api } from '../lib/api'
import { NowPlaying } from '../components/NowPlaying'
import { Icon } from '../components/Icon'
import { MediaCard } from '../components/MediaCard'
import { Seg } from '../components/Seg'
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
  let retry = 1500 // cresce a cada queda seguida, para um Wi-Fi ruim não reiniciar o vídeo de todos

  const start = async () => {
    abort?.abort()
    const ac = new AbortController()
    abort = ac
    const since = Date.now()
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
      if (!ac.signal.aborted) console.warn('espelho:', (e as Error).message)
    } finally {
      clearInterval(tick)
      clearTimeout(idle)
      cancelAnimationFrame(raf)
      ;(latest as VideoFrame | null)?.close(); latest = null
      if (dec.state !== 'closed') dec.close()
    }
    if (ac.signal.aborted || stopped || !live()) return
    if (Date.now() - since > 20_000) retry = 1500
    setStatus('conexão caiu; reconectando…')
    setTimeout(() => { if (abort === ac && !stopped && live()) start() }, retry)
    retry = Math.min(retry * 2, 15_000)
  }

  let typing = Promise.resolve()
  // Tela cheia: Fullscreen API no navegador; no app do celular (WebView sem a API) via ponte nativa
  const bridge = () => (window as unknown as { ExorcistBeam?: { setFullscreen?: (on: boolean) => void } }).ExorcistBeam
  const coarse = typeof matchMedia !== 'undefined' && matchMedia('(pointer: coarse)').matches
  const [fs, setFs] = createSignal(false)
  const [menu, setMenu] = createSignal(false)
  const [ui, setUi] = createSignal(true)
  let wrap!: HTMLDivElement
  let kbd!: HTMLInputElement
  let hideT: number | undefined
  const poke = () => { setUi(true); clearTimeout(hideT); hideT = window.setTimeout(() => { if (!menu()) setUi(false) }, 3000) }
  const enterFs = async () => {
    setMenu(false)
    const b = bridge()
    if (b?.setFullscreen) b.setFullscreen(true)
    else {
      try { await wrap.requestFullscreen?.({ navigationUI: 'hide' }) } catch { /* sem API: segue so com CSS */ }
      const o = screen.orientation as ScreenOrientation & { lock?: (o: string) => Promise<void> }
      if (coarse) o?.lock?.('landscape').catch(() => {})
    }
    setFs(true); poke()
  }
  const exitFs = () => {
    setMenu(false); setFs(false)
    const b = bridge()
    if (b?.setFullscreen) b.setFullscreen(false)
    try { screen.orientation?.unlock?.() } catch { /* ok */ }
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
  }
  const toggleFs = () => (fs() ? exitFs() : enterFs())
  const onFsChange = () => { if (!document.fullscreenElement && fs() && !bridge()?.setFullscreen) exitFs() } // Esc do navegador
  const onNativeExit = () => { setMenu(false); setFs(false) } // voltar do Android
  const onDocKey = (e: KeyboardEvent) => {
    const t = e.target as HTMLElement
    if (!live() || e.ctrlKey || e.metaKey || e.altKey || t.closest?.('input, textarea, [contenteditable], .mirror')) return
    if (e.key === 'f' || e.key === 'F') { e.preventDefault(); toggleFs() }
  }
  document.addEventListener('fullscreenchange', onFsChange)
  document.addEventListener('keydown', onDocKey)
  window.addEventListener('beam-exit-fullscreen', onNativeExit)
  onCleanup(() => {
    document.removeEventListener('fullscreenchange', onFsChange)
    document.removeEventListener('keydown', onDocKey)
    window.removeEventListener('beam-exit-fullscreen', onNativeExit)
    clearTimeout(hideT)
    if (fs()) exitFs()
  })
  // teclado virtual no celular: campo escondido que repassa o que for digitado
  const openKbd = () => { setMenu(false); kbd.value = ''; kbd.focus() }
  const kbdInput = () => {
    const v = kbd.value; kbd.value = ''
    if (v) typing = typing.then(() => api.text(v)).catch(() => notify('Não deu para digitar no projetor'))
  }

  const stop = () => { if (fs()) exitFs(); abort?.abort(); abort = null; setLive(false); setFps(0); setKbps(0) }
  const goLive = () => { stopped = false; retry = 1500; setStatus("conectando…"); setLive(true); setTimeout(start, 0) } // setTimeout: espera o canvas aparecer
  onCleanup(() => { stopped = true; abort?.abort() })
  // sem print ainda (abriu direto no Espelho): busca um so, para o fundo congelado
  if (!shotUrl()) api.preview(640).then((r) => setShotUrl(URL.createObjectURL(r.blob))).catch(() => {})

  const changeQ = (v: Q) => { setQ(v); localStorage.setItem('hy300.mirrorQ', v); retry = 1500; if (live()) start() }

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
          <p class="muted" style={{ 'font-size': '13px' }}>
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
          <p class="hint">Nada é transmitido até você tocar. Ao sair desta aba, a transmissão para.</p>
        </>
      }>
      <div class={`mirror-wrap${fs() ? ' fs' : ''}${fs() && coarse ? ' fs-mobile' : ''}${fs() && !ui() ? ' idle' : ''}`} ref={wrap} onPointerMove={() => fs() && poke()} onPointerDown={() => fs() && poke()}>
      <section class="mirror glass" tabindex="0" data-testid="mirror-view" aria-label="Espelho: digite para enviar ao projetor"
        onKeyDown={onKey} onFocus={() => setFocused(true)} onBlur={() => setFocused(false)}>
        <canvas ref={canvas} style={ptr() === 'mouse' && touch() ? { cursor: 'none' } : undefined} onPointerMove={(e) => ptr() === 'mouse' && touch() && mMove(e)} onWheel={mWheel} onContextMenu={(e) => e.preventDefault()} width="1024" height="600" data-testid="mirror-canvas" class={touch() ? undefined : 'no-touch'} aria-label="Tela do projetor ao vivo; toque para clicar, arraste para deslizar"
          onPointerDown={down} onPointerUp={up} />
        <Show when={status()}><span class="pill mirror-status">{status()}</span></Show>
        <Show when={fs() && coarse}>
          <span class="mirror-fs-stats" data-testid="mirror-fs-stats">{fps()} fps · {kbps()} kbps</span>
        </Show>
        <Show when={focused() || locked()}>
          <span class="pill mirror-hint" data-testid="mirror-hint">⌨ Digite para enviar ao projetor{locked() ? ' · Esc solta o mouse' : ''}</span>
        </Show>
      </section>
      <div class="mirror-bar">
        <Seg label="Qualidade" value={q()} onPick={changeQ} items={[['baixa', 'Leve', 'Mais rápido, menos detalhe'], ['media', 'Normal', 'Equilíbrio entre rapidez e detalhe'], ['alta', 'Nítida', 'Mais detalhe, pode atrasar']]} />
        <Seg label="Teto de FPS" value={maxFps()} onPick={pickFps} items={[15, 30, 60].map((n) => [n, String(n), `Desenhar no máximo ${n} quadros por segundo`])} />
        <Seg label="Modo do ponteiro" testid="mirror-mode" value={ptr()} onPick={setPtr} items={[['touch', 'Toque', 'Clique vira toque na tela'], ['mouse', 'Mouse', 'Modo mouse: seta do Android; direito = voltar, roda = rolar']]} />
        <button class="touch-toggle" aria-pressed={String(touch()) as 'true' | 'false'} data-testid="mirror-touch" data-tip="Toque e mouse na tela espelhada" aria-label="Toque e mouse na tela espelhada" onClick={() => setTouch(!touch())}><Icon name="finger" /></button>
        <button class="touch-toggle" data-testid="mirror-fullscreen" data-tip={fs() ? 'Sair da tela cheia (F)' : 'Tela cheia (F)'} aria-label={fs() ? 'Sair da tela cheia' : 'Tela cheia'} onClick={toggleFs}><Icon name={fs() ? 'minimize' : 'maximize'} /></button>
        <button onClick={stop}>Parar</button>
        <span class="hint" data-testid="mirror-stats">{fps()} fps · {kbps()} kbps</span>
      </div>
      <div class="keys nav3">
        <button data-tip="Voltar" aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
        <button data-tip="Home" aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
        <button data-tip="Menu" aria-label="Menu" onClick={() => press('menu')}><Icon name="menu" /></button>
      </div>
      <MediaCard />
      <input ref={kbd} class="mirror-kbd sr-only" aria-label="Teclado do projetor" autocomplete="off" autocapitalize="off" onKeyDown={onKey} onInput={kbdInput} />
      <Show when={fs() && coarse}>
        {/* barra de navegacao no estilo da do Android em paisagem: faixa vertical na borda direita */}
        <nav class="mirror-nav" aria-label="Navegação do projetor">
          <button data-tip="Mais controles" aria-label="Mais controles" data-testid="mirror-more" onClick={() => setMenu(!menu())}><Icon name="dots" /></button>
          <button data-tip="Menu" aria-label="Menu" onClick={() => press('menu')}><svg viewBox="0 0 24 24" width="18" height="18"><rect x="5" y="5" width="14" height="14" rx="2" fill="none" stroke="currentColor" stroke-width="2.2" /></svg></button>
          <button data-tip="Home" aria-label="Home" onClick={() => press('home')}><svg viewBox="0 0 24 24" width="20" height="20"><circle cx="12" cy="12" r="8" fill="none" stroke="currentColor" stroke-width="2.2" /></svg></button>
          <button data-tip="Voltar" aria-label="Voltar" onClick={() => press('back')}><svg viewBox="0 0 24 24" width="18" height="18"><path d="M17 4 L6 12 L17 20 Z" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linejoin="round" /></svg></button>
        </nav>
        <Show when={menu()}>
          <div class="mirror-menu glass" role="dialog" aria-label="Controles do espelho" data-testid="mirror-menu">
            <Seg label="Qualidade" value={q()} onPick={changeQ} items={[['baixa', 'Leve', 'Mais rápido, menos detalhe'], ['media', 'Normal', 'Equilíbrio entre rapidez e detalhe'], ['alta', 'Nítida', 'Mais detalhe, pode atrasar']]} />
            <Seg label="Teto de FPS" value={maxFps()} onPick={pickFps} items={[15, 30, 60].map((n) => [n, String(n), `Desenhar no máximo ${n} quadros por segundo`])} />
            <Seg label="Modo do ponteiro" testid="mirror-mode" value={ptr()} onPick={setPtr} items={[['touch', 'Toque', 'Clique vira toque na tela'], ['mouse', 'Mouse', 'Modo mouse: seta do Android; direito = voltar, roda = rolar']]} />
            <div class="mirror-menu-row">
              <button aria-pressed={String(touch()) as 'true' | 'false'} onClick={() => setTouch(!touch())}><Icon name="finger" /> Toque na tela</button>
              <button onClick={openKbd}><Icon name="keyboard" /> Teclado</button>
            </div>
            <MediaCard compact />
            <div class="mirror-menu-row">
              <button onClick={exitFs}><Icon name="minimize" /> Sair da tela cheia</button>
              <button onClick={stop}>Parar</button>
            </div>
          </div>
        </Show>
      </Show>
      </div>
      </Show>
    </Show>
  )
}
