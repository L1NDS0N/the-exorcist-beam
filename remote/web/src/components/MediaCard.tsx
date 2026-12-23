import { Show, createSignal, onCleanup } from 'solid-js'
import { press, refreshState, state } from '../lib/store'
import { Icon } from './Icon'

/**
 * "Tocando agora" compacto, no estilo do card de midia do Android: so aparece quando ha sessao
 * de midia (tocando ou pausada). Consulta o projetor a cada 4 s apenas enquanto esta na tela.
 * Capa: o dumpsys nao expoe a arte do album, entao usa o icone do app.
 */
export function MediaCard(p: { compact?: boolean }) {
  const np = () => state()?.nowPlaying
  const [busy, setBusy] = createSignal('')
  const poll = () => { if (document.visibilityState === 'visible') refreshState({ np: true }) }
  poll()
  const t = window.setInterval(poll, 4000)
  onCleanup(() => clearInterval(t))
  const act = async (k: 'previous' | 'playpause' | 'next') => {
    setBusy(k)
    try { await press(k); await new Promise((r) => setTimeout(r, 500)); await refreshState({ np: true }) } finally { setBusy('') }
  }
  const btn = (k: 'previous' | 'playpause' | 'next', tip: string, icon: () => 'prev' | 'next' | 'play' | 'pause') => (
    <button class={k === 'playpause' ? 'mc-main' : undefined} data-tip={tip} aria-label={tip} disabled={!!busy()} onClick={() => act(k)}>
      <Show when={busy() === k} fallback={<Icon name={icon()} />}><span class="nv-spin"><Icon name="loader" /></span></Show>
    </button>
  )
  return (
    <Show when={np()?.session}>
      <section class={`media-card glass${p.compact ? ' compact' : ''}`} aria-label="Tocando agora" data-testid="media-card">
        <img class="mc-art" src={`/api/apps/${encodeURIComponent(np()!.package)}/icon`} alt="" onError={(e) => { e.currentTarget.style.visibility = 'hidden' }} />
        <div class="mc-text">
          <div class="mc-title">{np()!.title || np()!.app}</div>
          <div class="mc-sub muted">{[np()!.artist, np()!.app].filter(Boolean).join(' · ')}</div>
        </div>
        <div class="mc-btns">
          {btn('previous', 'Anterior', () => 'prev')}
          {btn('playpause', np()!.playing ? 'Pausar' : 'Continuar', () => (np()!.playing ? 'pause' : 'play'))}
          {btn('next', 'Próximo', () => 'next')}
        </div>
      </section>
    </Show>
  )
}
