/** URLs do Noto Emoji e prévias paradas: leve, fica no pacote principal (avatares, reações). */

/** Sequências: codepoints unidos por "_", sem o seletor fe0f. */
export const notoUrl = (cp: string) => `https://fonts.gstatic.com/s/e/notoemoji/latest/${cp.toLowerCase().split(/[_\s-]+/).filter((x) => x !== 'fe0f').join('_')}/512.webp`

/** Prévia parada do Noto (128 px, PNG), mais leve que o WebP animado de 512 px. */
export const notoStill = (cp: string) => notoUrl(cp).replace(/512\.webp$/, '128.png')

/**
 * Versão parada de uma URL animada conhecida (Noto ou memegen), para a regra da #60:
 * anima só sob demanda. Desconhecida = null (mostra a própria imagem, com lazy loading).
 */
export function stillOf(url?: string): string | null {
  if (!url) return null
  const n = url.match(/^(https:\/\/fonts\.gstatic\.com\/s\/e\/notoemoji\/latest\/[0-9a-f_]+\/)512\.webp$/)
  if (n) return `${n[1]}128.png`
  const m = url.match(/^(https:\/\/api\.memegen\.link\/images\/[^?]+)\.webp(\?.*)?$/)
  if (m) return `${m[1]}.jpg${m[2] ?? ''}`
  return null
}

export const reducedMotion = () => typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches
