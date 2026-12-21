import { press, notify } from '../lib/store'
import { Icon } from './Icon'

/** D-pad circular do controle. */
export function DPad() {
  return (
    <div class="dpad" role="group" aria-label="Direcional">
      <button class="u" aria-label="Cima" onClick={() => press('up')}><Icon name="up" /></button>
      <button class="d" aria-label="Baixo" onClick={() => press('down')}><Icon name="down" /></button>
      <button class="l" aria-label="Esquerda" onClick={() => press('left')}><Icon name="left" /></button>
      <button class="r" aria-label="Direita" onClick={() => press('right')}><Icon name="right" /></button>
      <button class="ok" aria-label="OK" onClick={() => press('ok')}>OK</button>
    </div>
  )
}

/** Fileira de teclas rapidas: voltar, home, voz, teclado e (opcional) programador ou volume. */
export function QuickKeys(p: { onKeyboard: () => void; onSchedule?: () => void }) {
  return (
    <div class="keys">
      <button aria-label="Voltar" onClick={() => press('back')}><Icon name="back" /></button>
      <button aria-label="Home" onClick={() => press('home')}><Icon name="home" /></button>
      <button class="lilac" aria-label="Falar" onClick={() => notify('Comando de voz chega no marco 2 (precisa de HTTPS)')}><Icon name="mic" /></button>
      <button class="blue" aria-label="Teclado" onClick={() => p.onKeyboard()}><Icon name="keyboard" /></button>
      {p.onSchedule
        ? <button class="pink" aria-label="Programar" onClick={() => p.onSchedule!()}><Icon name="clock" /></button>
        : <button aria-label="Menu" onClick={() => press('menu')}><Icon name="menu" /></button>}
    </div>
  )
}

/** Volume e pausa. */
export function MediaKeys() {
  return (
    <div class="keys" style={{ 'grid-template-columns': 'repeat(4, minmax(0, 1fr))' }}>
      <button aria-label="Diminuir volume" onClick={() => press('voldown')}><Icon name="volDown" /></button>
      <button aria-label="Mudo" onClick={() => press('mute')}><Icon name="mute" /></button>
      <button aria-label="Pausar" onClick={() => press('playpause')}><Icon name="pause" /></button>
      <button aria-label="Aumentar volume" onClick={() => press('volup')}><Icon name="volUp" /></button>
    </div>
  )
}
