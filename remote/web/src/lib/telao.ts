import { createSignal } from 'solid-js'

/**
 * Recados do miolo de cada jogo para a faixa do topo do telão: quem está em destaque
 * (o avatar cresce e ganha contorno amarelo) e quem já respondeu (ponto verde).
 */
const [spot, setSpot] = createSignal<string | undefined>(undefined)
const [answered, setAnswered] = createSignal<string[] | undefined>(undefined)
export { answered, setAnswered, setSpot, spot }

/** Ponto de status: verde respondeu, laranja pensando, cinza fora. */
export function statusOf(p: { id: string; online: boolean }, done: string[] | undefined): 'off' | 'done' | 'think' {
  if (!p.online) return 'off'
  return done?.includes(p.id) ? 'done' : 'think'
}
