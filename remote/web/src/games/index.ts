import { lazy, type Component } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import './games.css'

/** Telas de um jogo. As regras ficam no projetor (agent/internal/games). */
export type GameUI = {
  /** Celular do jogador. */
  Phone: Component<{ room: RoomState; link: RoomLink }>
  /** Telão: letras grandes, só leitura. */
  Tv: Component<{ room: RoomState; link: RoomLink }>
  /** Formulário próprio (só para jogo que não declara opções no agente; #104). */
  Options?: Component<{ start: (options: unknown) => void }>
  /**
   * Ajusta as opções do formulário padrão antes de mandar (ex.: sortear o monte do
   * repertório no navegador, buscar palavras da internet). Sem ele, vão como estão.
   */
  prepare?: (options: Record<string, unknown>) => Promise<unknown> | unknown
}

/** Cada jogo vira um pedaço de JS próprio: a sala só baixa o jogo que está rodando. */
const game = (load: () => Promise<GameUI>, options = true): GameUI => ({
  Phone: lazy(() => load().then((g) => ({ default: g.Phone }))),
  Tv: lazy(() => load().then((g) => ({ default: g.Tv }))),
  Options: options ? lazy(() => load().then((g) => ({ default: g.Options! }))) : undefined,
  prepare: (o) => load().then((g) => (g.prepare ? g.prepare(o) : o)),
})

/** Jogo novo = uma linha aqui, com o mesmo id do catálogo do agente. */
export const gameUIs: Record<string, GameUI> = {
  adedanha: game(() => import('./Adedanha').then((m) => m.adedanha)),
  megasenha: game(() => import('./Megasenha').then((m) => m.megasenha)),
  naval: game(() => import('./Naval').then((m) => m.naval)),
  velha: game(() => import('./Velha').then((m) => m.velha)),
  quemsou: game(() => import('./QuemSou').then((m) => m.quemsou)),
  bomba: game(() => import('./Bomba').then((m) => m.bomba)),
  quiz: game(() => import('./Quiz').then((m) => m.quiz)),
  bandeiras: game(() => import('./Bandeiras').then((m) => m.bandeiras)),
  escada: game(() => import('./Escada').then((m) => m.escada)),
  memes: game(() => import('./Memes').then((m) => m.memes)),
  oito: game(() => import('./Oito').then((m) => m.oito)),
  royale: game(() => import('./Royale').then((m) => m.royale)),
  fantasma: game(() => import('./Fantasma').then((m) => m.fantasma)),
  mestre: game(() => import('./Mestre').then((m) => m.mestre)),
  rabisco: game(() => import('./Rabisco').then((m) => m.rabisco)),
  cadeia: game(() => import('./Cadeia').then((m) => m.cadeia)),
  infiltrado: game(() => import('./Infiltrado').then((m) => m.infiltrado)),
  duplas: game(() => import('./Duplas').then((m) => m.duplas)),
  detetive: game(() => import('./Detetive').then((m) => m.detetive)),
  fuga: game(() => import('./Fuga').then((m) => m.fuga)),
  pistas: game(() => import('./Pistas').then((m) => m.pistas)),
  forca: game(() => import('./Forca').then((m) => m.forca)),
  bingo: game(() => import('./Bingo').then((m) => m.bingo)),
  mimica: game(() => import('./Mimica').then((m) => m.mimica)),
  grade: game(() => import('./Grade').then((m) => m.grade)),
  batata: game(() => import('./Batata').then((m) => m.batata)),
  costas: game(() => import('./Costas').then((m) => m.costas)),
  stopimg: game(() => import('./StopImg').then((m) => m.stopimg)),
  domino: game(() => import('./Domino').then((m) => m.domino)),
  termometro: game(() => import('./Termometro').then((m) => m.termometro)),
  sequencia: game(() => import('./Sequencia').then((m) => m.sequencia)),
  letra: game(() => import('./Letra').then((m) => m.letra)),
  memoria: game(() => import('./Memoria').then((m) => m.memoria)),
  quebracabeca: game(() => import('./QuebraCabeca').then((m) => m.quebracabeca)),
  mentira: game(() => import('./Mentira').then((m) => m.mentira)),
  quemfamilia: game(() => import('./QuemFamilia').then((m) => m.quemfamilia)),
  proibida: game(() => import('./Proibida').then((m) => m.proibida)),
  descarta: game(() => import('./Descarta').then((m) => m.descarta)),
}
