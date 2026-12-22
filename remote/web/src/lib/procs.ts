import type { Proc } from './api'

/** Tooltip do botao de encerrar: o motivo quando o processo e protegido. */
export const killTip = (p: Proc) => (p.protected ? `Protegido: ${p.protected}` : 'Encerrar processo')

/** Pergunta de confirmacao antes de encerrar. */
export const killQuestion = (p: Proc) => `Encerrar ${p.name} (pid ${p.pid})? O que não foi salvo nele se perde.`
