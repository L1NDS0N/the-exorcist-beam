import type { IconName } from './icons'

/** Atalhos secundarios do controle (fora do fluxo principal D-pad/voltar/home/play/volume). */
export type ShortcutId = 'keyboard' | 'touchpad' | 'mic' | 'mute' | 'hdmi' | 'settings' | 'wifi' | 'bluetooth' | 'schedule' | 'light' | 'menu'

export const catalog: Record<ShortcutId, { label: string; icon: IconName }> = {
  keyboard: { label: 'Teclado', icon: 'keyboard' },
  touchpad: { label: 'Touchpad', icon: 'finger' },
  mic: { label: 'Voz', icon: 'mic' },
  mute: { label: 'Mudo', icon: 'mute' },
  hdmi: { label: 'HDMI', icon: 'hdmi' },
  settings: { label: 'Configurações', icon: 'settings' },
  wifi: { label: 'Wi-Fi', icon: 'wifi' },
  bluetooth: { label: 'Bluetooth', icon: 'bluetooth' },
  schedule: { label: 'Programar', icon: 'clock' },
  light: { label: 'Apagar luz', icon: 'bulbOff' },
  menu: { label: 'Menu', icon: 'menu' },
}

/** Atalhos que o modo convidado não libera. */
const adminOnly: ShortcutId[] = ['hdmi', 'settings', 'wifi', 'bluetooth', 'schedule']
export const allowed = (list: ShortcutId[], guest: boolean): ShortcutId[] => (guest ? list.filter((x) => !adminOnly.includes(x)) : list)

export const allIds = Object.keys(catalog) as ShortcutId[]
export const defaultShortcuts: ShortcutId[] = ['keyboard', 'touchpad', 'mute', 'hdmi', 'settings', 'schedule', 'light', 'mic', 'menu']

/** Le a lista salva, descartando ids desconhecidos/repetidos; vazio ou invalido = padrao. */
export function normalize(saved: unknown): ShortcutId[] {
  if (!Array.isArray(saved)) return [...defaultShortcuts]
  const out: ShortcutId[] = []
  for (const x of saved) if (allIds.includes(x as ShortcutId) && !out.includes(x as ShortcutId)) out.push(x as ShortcutId)
  return out
}

/** Move um atalho uma posicao (dir -1 = sobe, +1 = desce). */
export function move(list: ShortcutId[], id: ShortcutId, dir: -1 | 1): ShortcutId[] {
  const i = list.indexOf(id), j = i + dir
  if (i < 0 || j < 0 || j >= list.length) return list
  const out = [...list]
  ;[out[i], out[j]] = [out[j], out[i]]
  return out
}

/** Liga/desliga um atalho (novo vai para o fim). */
export function toggle(list: ShortcutId[], id: ShortcutId): ShortcutId[] {
  return list.includes(id) ? list.filter((x) => x !== id) : [...list, id]
}
