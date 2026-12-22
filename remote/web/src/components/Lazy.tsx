import { Errored, Loading } from 'solid-js'
import type { JSX } from '@solidjs/web'
import { Icon } from './Icon'

/** Esqueleto de página enquanto o pedaço de JS chega (mesma altura de um card, sem pulo de layout). */
export function PageSkeleton() {
  return (
    <section class="card skeleton" aria-busy="true" aria-label="Carregando" data-testid="chunk-loading">
      <span class="sk sk-line short" />
      <span class="sk sk-line" style={{ 'margin-top': '14px' }} />
      <span class="sk sk-line" style={{ 'margin-top': '10px' }} />
      <span class="sk sk-line short" style={{ 'margin-top': '10px' }} />
    </section>
  )
}

/** Aviso quando um pedaço não carregou (offline e nunca aberto antes). */
function ChunkError() {
  return (
    <section class="card" role="alert" data-testid="chunk-error">
      <h2><Icon name="close" /> Não deu para abrir esta parte</h2>
      <p class="hint">Parece que você está sem conexão com o projetor e esta tela ainda não foi aberta neste aparelho. Confira o Wi-Fi e tente de novo.</p>
      <button data-tip="Recarregar o painel e tentar de novo" class="primary" onClick={() => location.reload()}>Tentar de novo</button>
    </section>
  )
}

/** Limite de carregamento para áreas com lazy(): skeleton enquanto carrega, aviso amigável se falhar. */
export function Chunk(p: { on?: unknown; fallback?: JSX.Element; children: JSX.Element }) {
  return (
    <Errored fallback={<ChunkError />}>
      <Loading on={p.on} fallback={p.fallback ?? <PageSkeleton />}>{p.children}</Loading>
    </Errored>
  )
}
