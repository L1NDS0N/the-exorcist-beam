import type { Component } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import { adedanha } from './Adedanha'
import { megasenha } from './Megasenha'
import { naval } from './Naval'
import { velha } from './Velha'
import { quemsou } from './QuemSou'

/** Telas de um jogo. As regras ficam no projetor (agent/internal/games). */
export type GameUI = {
  /** Celular do jogador. */
  Phone: Component<{ room: RoomState; link: RoomLink }>
  /** Telão: letras grandes, só leitura. */
  Tv: Component<{ room: RoomState; link: RoomLink }>
  /** Opções antes de começar; sem ele, o jogo começa direto. */
  Options?: Component<{ start: (options: unknown) => void }>
}

/** Jogo novo = uma linha aqui, com o mesmo id do catálogo do agente. */
export const gameUIs: Record<string, GameUI> = { adedanha, megasenha, naval, velha, quemsou }
