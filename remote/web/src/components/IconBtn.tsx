import { Icon } from './Icon'
import type { IconName } from '../lib/icons'

/** Botao de icone com tooltip (regra #23). */
export function IconBtn(p: { icon: IconName; tip: string; onClick: () => void; primary?: boolean; testid?: string }) {
  return (
    <button class={p.primary ? 'icon-btn primary' : 'icon-btn'} aria-label={p.tip} data-tip={p.tip} onClick={p.onClick} data-testid={p.testid}>
      <Icon name={p.icon} />
    </button>
  )
}
