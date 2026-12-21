import { icons, type IconName } from '../lib/icons'

/** Icone SVG do Tabler embutido (so os usados entram no bundle). */
export const Icon = (p: { name: IconName }) => <span class="ic" aria-hidden="true" innerHTML={icons[p.name]} />
