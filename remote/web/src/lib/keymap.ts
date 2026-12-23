export type RemoteKey =
  | 'up' | 'down' | 'left' | 'right' | 'ok' | 'back' | 'home' | 'menu'
  | 'playpause' | 'play' | 'next' | 'previous' | 'volup' | 'voldown' | 'mute' | 'sleep' | 'wakeup' | 'enter' | 'del' | 'tab'

export type Shortcut = { kind: 'key'; key: RemoteKey } | { kind: 'ui'; action: 'type' | 'help' | 'voice' | 'talk' }

/** Mapeia uma tecla do teclado do PC para uma acao do controle (null = ignorar). */
export function shortcutFor(e: { key: string; ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean }): Shortcut | null {
  if (e.ctrlKey || e.metaKey || e.altKey) return null
  const map: Record<string, RemoteKey> = {
    ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right',
    Enter: 'ok', Escape: 'back', Backspace: 'back',
    h: 'home', H: 'home', m: 'menu', M: 'menu', ' ': 'playpause',
    '+': 'volup', '=': 'volup', '-': 'voldown', '0': 'mute',
  }
  if (map[e.key]) return { kind: 'key', key: map[e.key] }
  if (e.key === 't' || e.key === 'T') return { kind: 'ui', action: 'type' }
  if (e.key === 'v' || e.key === 'V') return { kind: 'ui', action: 'voice' }
  if (e.key === 'f' || e.key === 'F') return { kind: 'ui', action: 'talk' } // segurar = falar no projetor (#12)
  if (e.key === '?') return { kind: 'ui', action: 'help' }
  return null
}

/** Nao captura atalhos enquanto o usuario digita num campo do painel. */
export function isTypingTarget(el: Element | null): boolean {
  if (!el) return false
  const tag = el.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (el as HTMLElement).isContentEditable === true
}

/** Botão ou link alcançado com Tab: Enter e espaço são dele. Focado por clique, seguem indo para o projetor. */
export function isKeyboardFocus(el: Element | null): boolean {
  return !!el && /^(BUTTON|A|SUMMARY)$/.test(el.tagName) && el.matches(':focus-visible')
}

/** Converte um gesto de touchpad (deslocamento em px) em tecla. */
export function gestureFor(dx: number, dy: number, threshold = 30): RemoteKey | null {
  if (Math.abs(dx) < threshold && Math.abs(dy) < threshold) return null
  if (Math.abs(dx) > Math.abs(dy)) return dx > 0 ? 'right' : 'left'
  return dy > 0 ? 'down' : 'up'
}
