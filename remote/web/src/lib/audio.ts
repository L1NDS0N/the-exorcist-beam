/** Perfis de som do alto-falante do projetor (efeitos globais aplicados pelo app do projetor). */
export type AudioProfileId = 'off' | 'voice' | 'movie' | 'music' | 'night' | 'loud' | 'custom'
export type AudioProfile = { profile: AudioProfileId; bands: number[]; pre: number }
export type AudioState = { audio: AudioProfile; bands: number[] }

export const PROFILES: { id: AudioProfileId; label: string; tip: string }[] = [
  { id: 'off', label: 'Desligado', tip: 'Som original do projetor; nada fica rodando' },
  { id: 'voice', label: 'Voz', tip: 'Corta o grave que embola e realça os diálogos' },
  { id: 'movie', label: 'Filmes', tip: 'Um pouco mais alto, com compressor e limitador' },
  { id: 'music', label: 'Música', tip: 'Curva suave, sem grave profundo que distorce' },
  { id: 'night', label: 'Noite', tip: 'Comprime os picos: explosões baixas, falas audíveis' },
  { id: 'loud', label: 'Mais alto', tip: 'Ganho extra com limitador para não estourar' },
  { id: 'custom', label: 'Personalizado', tip: 'Ajuste banda a banda' },
]

/** Rótulo curto da frequência (60 Hz, 2,4 kHz). */
export function hzLabel(hz: number): string {
  return hz >= 1000 ? `${String(hz / 1000).replace('.', ',')} kHz` : `${hz} Hz`
}

/** Ganho com sinal (+3 dB, -2,5 dB, 0 dB). */
export function dbLabel(db: number): string {
  const s = String(Math.round(db * 10) / 10).replace('.', ',')
  return `${db > 0 ? '+' : ''}${s} dB`
}

/** Bandas no tamanho certo e na faixa aceita pelo agente (-12..12 dB). */
export function fitBands(bands: number[] | null | undefined, n: number): number[] {
  return Array.from({ length: n }, (_, i) => Math.min(12, Math.max(-12, Number(bands?.[i]) || 0)))
}
