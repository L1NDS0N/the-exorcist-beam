/**
 * Leitura de H.264 Annex B em fluxo: separa NALs pelos start codes e monta
 * um pedaco por quadro (SPS/PPS/SEI pendentes + a fatia do quadro).
 */
export type Frame = { data: Uint8Array; key: boolean }

export const nalType = (nal: Uint8Array) => nal[0] & 0x1f

/** Codec string do WebCodecs a partir do SPS: "avc1.PPCCLL". */
export function codecFromSps(sps: Uint8Array): string {
  const hex = (n: number) => n.toString(16).padStart(2, '0')
  return `avc1.${hex(sps[1])}${hex(sps[2])}${hex(sps[3])}`
}

const START = new Uint8Array([0, 0, 0, 1])

export class AnnexBReader {
  private buf = new Uint8Array(0)
  private pending: Uint8Array[] = []
  sps: Uint8Array | null = null

  /** Recebe bytes do fluxo e devolve os quadros completos. */
  push(chunk: Uint8Array): Frame[] {
    const b = new Uint8Array(this.buf.length + chunk.length)
    b.set(this.buf); b.set(chunk, this.buf.length)
    const starts: number[] = []
    for (let i = 0; i + 2 < b.length; i++) {
      if (b[i] === 0 && b[i + 1] === 0 && b[i + 2] === 1) { starts.push(i + 3); i += 2 }
    }
    const out: Frame[] = []
    // a ultima NAL pode estar incompleta: fica no buffer
    for (let k = 0; k + 1 < starts.length; k++) {
      let end = starts[k + 1] - 3
      if (end > 0 && b[end - 1] === 0) end-- // start code de 4 bytes
      const f = this.nal(b.subarray(starts[k], end))
      if (f) out.push(f)
    }
    if (starts.length) {
      let keepFrom = starts[starts.length - 1] - 3
      if (keepFrom > 0 && b[keepFrom - 1] === 0) keepFrom--
      this.buf = b.slice(keepFrom)
    } else {
      this.buf = b.length > 4 ? b.slice(b.length - 4) : b
    }
    return out
  }

  /** Fluxo parou (tela estatica): a NAL do buffer esta completa, entrega. */
  flush(): Frame[] {
    const b = this.buf
    this.buf = new Uint8Array(0)
    let i = 0
    while (i < b.length && b[i] === 0) i++
    if (i < 2 || b[i] !== 1) return []
    const f = this.nal(b.subarray(i + 1))
    return f ? [f] : []
  }

  private nal(nal: Uint8Array): Frame | null {
    if (!nal.length) return null
    const t = nalType(nal)
    if (t === 7) this.sps = nal.slice()
    if (t !== 1 && t !== 5) { // nao e fatia de imagem: guarda para o proximo quadro
      this.pending.push(nal.slice())
      return null
    }
    const parts = [...this.pending, nal]
    this.pending = []
    const size = parts.reduce((n, p) => n + 4 + p.length, 0)
    const data = new Uint8Array(size)
    let o = 0
    for (const p of parts) { data.set(START, o); data.set(p, o + 4); o += 4 + p.length }
    return { data, key: t === 5 }
  }
}
