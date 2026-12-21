import { For, Show, createSignal, onCleanup, onSettled } from 'solid-js'
import { api, type CastState } from '../lib/api'
import { notify } from '../lib/store'

const fmt = (ms: number) => {
  const s = Math.max(0, Math.floor(ms / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}
const speeds = ['0.5', '0.75', '1', '1.25', '1.5', '2']
const boosts: [string, string][] = [['0', 'Normal'], ['600', '+6 dB'], ['1200', '+12 dB']]

/** Enviar midia do celular para tocar no projetor. So consulta o estado enquanto esta tela esta aberta. */
export function Media() {
  const [st, setSt] = createSignal<CastState | null>(null)
  const [sending, setSending] = createSignal('')
  const load = () => api.cast().then(setSt).catch(() => {})
  let timer = 0
  onSettled(() => { load(); timer = window.setInterval(load, 2000) })
  onCleanup(() => clearInterval(timer))
  const ctl = (cmd: string, v = '') => api.castControl(cmd, v).then(load).catch((e) => notify((e as Error).message))

  let file!: HTMLInputElement
  const send = async () => {
    const fs = Array.from(file.files ?? [])
    for (const [i, f] of fs.entries()) {
      setSending(`${f.name} (${i + 1}/${fs.length})`)
      try { await api.castUpload(f, i === 0 && !st()?.status) } catch (e) { notify((e as Error).message) }
    }
    setSending(''); file.value = ''; load()
  }
  let link!: HTMLInputElement
  const addLink = async (e: Event) => {
    e.preventDefault()
    try { await api.castLink(link.value, true); link.value = ''; load() } catch (err) { notify((err as Error).message) }
  }
  const s = () => st()?.status
  return (
    <>
      <section class="card">
        <label class="field">Vídeos, músicas ou fotos do celular
          <input ref={file} type="file" multiple accept="video/*,audio/*,image/*,.mkv,.m3u8" onChange={send} disabled={!!sending()} data-testid="cast-file" />
        </label>
        <Show when={sending()}><p class="hint">Enviando {sending()}…</p></Show>
        <form onSubmit={addLink} style={{ display: 'flex', gap: '8px' }}>
          <input ref={link} type="url" placeholder="Ou cole um link (mp4, mp3, m3u8…)" aria-label="Link de mídia" style={{ flex: 1 }} data-testid="cast-link" />
          <button class="primary" type="submit">Tocar</button>
        </form>
      </section>

      <Show when={s()}>
        {(p) => (
          <section class="card" data-testid="cast-player">
            <b>{p().kind === 'audio' ? '♪ ' : ''}{p().title}</b>
            <Show when={p().kind !== 'image'}>
              <input type="range" min="0" max={p().duration || 1} value={p().position} aria-label="Posição"
                onChange={(e) => ctl('seek', String(Math.round(+e.currentTarget.value)))} />
              <span class="hint">{fmt(p().position)} / {fmt(p().duration)}</span>
              <div class="cast-btns">
                <button onClick={() => api.castPlay('', -1).then(load)} aria-label="Anterior">⏮</button>
                <button onClick={() => ctl('rel', '-10000')} aria-label="Voltar 10 s">⏪</button>
                <button class="primary" onClick={() => ctl('toggle')} aria-label={p().playing ? 'Pausar' : 'Tocar'}>{p().playing ? '⏸' : '▶'}</button>
                <button onClick={() => ctl('rel', '10000')} aria-label="Avançar 10 s">⏩</button>
                <button onClick={() => api.castPlay('', 1).then(load)} aria-label="Próximo">⏭</button>
              </div>
              <label class="field">Velocidade
                <select value={String(p().speed)} onChange={(e) => ctl('speed', e.currentTarget.value)} data-testid="cast-speed">
                  <For each={speeds}>{(v) => <option value={v}>{v}×</option>}</For>
                </select>
              </label>
              <label class="field">Volume extra
                <select value={String(p().boost)} onChange={(e) => ctl('boost', e.currentTarget.value)}>
                  <For each={boosts}>{(b) => <option value={b[0]}>{b[1]}</option>}</For>
                </select>
              </label>
              <Show when={p().presets?.length}>
                <label class="field">Equalizador
                  <select value={String(p().eq)} onChange={(e) => ctl('eq', e.currentTarget.value)}>
                    <option value="-1">Normal</option>
                    <For each={p().presets}>{(n, i) => <option value={String(i())}>{n}</option>}</For>
                  </select>
                </label>
              </Show>
            </Show>
            <button onClick={() => ctl('stop')}>Fechar o player</button>
          </section>
        )}
      </Show>

      <Show when={st()?.queue.length}>
        <section class="card app-list">
          <h2>Fila</h2>
          <For each={st()!.queue}>{(it, i) => (
            <div class="store-hit" data-testid="cast-item">
              <span style={{ flex: 1 }}>{i() === st()!.current ? '▶ ' : ''}{it.kind === 'audio' ? '♪' : it.kind === 'image' ? '🖼' : '🎬'} {it.name}</span>
              <button onClick={() => api.castPlay(it.id, 0).then(load)}>Tocar</button>
              <button aria-label="Tirar da fila" onClick={() => api.castRemove(it.id).then(load)}>✕</button>
            </div>
          )}</For>
        </section>
      </Show>
    </>
  )
}
