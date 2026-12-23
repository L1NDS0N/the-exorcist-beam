import { describe, expect, it } from 'vitest'
import { gestureFor, isKeyboardFocus, isTypingTarget, shortcutFor } from './keymap'

describe('shortcutFor', () => {
  it('setas, enter e esc viram teclas do controle', () => {
    expect(shortcutFor({ key: 'ArrowUp' })).toEqual({ kind: 'key', key: 'up' })
    expect(shortcutFor({ key: 'Enter' })).toEqual({ kind: 'key', key: 'ok' })
    expect(shortcutFor({ key: 'Escape' })).toEqual({ kind: 'key', key: 'back' })
    expect(shortcutFor({ key: ' ' })).toEqual({ kind: 'key', key: 'playpause' })
  })
  it('T, V e ? sao acoes de interface', () => {
    expect(shortcutFor({ key: 't' })).toEqual({ kind: 'ui', action: 'type' })
    expect(shortcutFor({ key: '?' })).toEqual({ kind: 'ui', action: 'help' })
  })
  it('ignora combinacoes com Ctrl (ex.: Ctrl+R recarrega a pagina)', () => {
    expect(shortcutFor({ key: 'r', ctrlKey: true })).toBeNull()
    expect(shortcutFor({ key: 'ArrowUp', ctrlKey: true })).toBeNull()
    expect(shortcutFor({ key: 'q' })).toBeNull()
  })
})

describe('isKeyboardFocus', () => {
  const el = (tagName: string, visible: boolean) => ({ tagName, matches: () => visible }) as unknown as Element
  it('Enter e espaço ficam com o botão só quando o foco veio do teclado', () => {
    expect(isKeyboardFocus(el('BUTTON', true))).toBe(true)
    expect(isKeyboardFocus(el('BUTTON', false))).toBe(false)
    expect(isKeyboardFocus(el('SECTION', true))).toBe(false)
    expect(isKeyboardFocus(null)).toBe(false)
  })
})

describe('isTypingTarget', () => {
  it('reconhece campos de texto', () => {
    expect(isTypingTarget({ tagName: 'INPUT' } as Element)).toBe(true)
    expect(isTypingTarget({ tagName: 'BUTTON' } as Element)).toBe(false)
    expect(isTypingTarget(null)).toBe(false)
  })
})

describe('gestureFor', () => {
  it('direcao dominante vence; movimento pequeno e toque', () => {
    expect(gestureFor(80, 10)).toBe('right')
    expect(gestureFor(-5, -60)).toBe('up')
    expect(gestureFor(10, 12)).toBeNull()
  })
})
