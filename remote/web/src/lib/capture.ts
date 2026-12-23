/** Explica por que o navegador não abriu o microfone ou a câmera (erro do getUserMedia). */
export function captureError(e: unknown, what: 'microfone' | 'câmera'): string {
  const o = what === 'câmera' ? 'a' : 'o'
  switch ((e as { name?: string } | null)?.name) {
    case 'NotAllowedError':
    case 'SecurityError': return `Sem permissão: libere ${o} ${what} para este site nas permissões do navegador ou do app`
    case 'NotFoundError':
    case 'OverconstrainedError': return `Este aparelho não tem ${what} disponível`
    case 'NotReadableError':
    case 'AbortError': return `Não deu para usar ${o} ${what}: outro app pode estar usando. Feche e tente de novo`
    default: return `Não deu para abrir ${o} ${what}`
  }
}
