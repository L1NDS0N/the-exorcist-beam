// Package preview converte a saida crua do `screencap` em um JPEG pequeno.
package preview

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
)

// ErrFormat indica saida do screencap em formato inesperado.
var ErrFormat = errors.New("screencap: formato inesperado")

// Frame e uma imagem reduzida e se ela e (quase) toda preta, o que indica DRM.
type Frame struct {
	JPEG  []byte
	Black bool
}

// FromRaw le o formato cru do `screencap` (sem -p): cabecalho com largura,
// altura e formato (+ dataspace a partir do Android 10), seguido de RGBA_8888.
// Reduz para no maximo maxW de largura (media de blocos) e codifica em JPEG.
func FromRaw(raw []byte, maxW, quality int) (Frame, error) {
	if len(raw) < 12 {
		return Frame{}, ErrFormat
	}
	w := int(binary.LittleEndian.Uint32(raw[0:]))
	h := int(binary.LittleEndian.Uint32(raw[4:]))
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 {
		return Frame{}, ErrFormat
	}
	px := w * h * 4
	var hdr int
	switch len(raw) - px {
	case 12, 16:
		hdr = len(raw) - px
	default:
		return Frame{}, ErrFormat
	}
	src := raw[hdr:]
	step := 1
	for w/step > maxW {
		step++
	}
	ow, oh := w/step, h/step
	dst := image.NewRGBA(image.Rect(0, 0, ow, oh))
	var lum uint64
	for y := 0; y < oh; y++ {
		for x := 0; x < ow; x++ {
			var r, g, b uint32
			for dy := 0; dy < step; dy++ {
				row := (y*step + dy) * w
				for dx := 0; dx < step; dx++ {
					i := (row + x*step + dx) * 4
					r += uint32(src[i])
					g += uint32(src[i+1])
					b += uint32(src[i+2])
				}
			}
			n := uint32(step * step)
			o := dst.PixOffset(x, y)
			dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8(r/n), uint8(g/n), uint8(b/n), 255
			lum += uint64(r/n + g/n + b/n)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}); err != nil {
		return Frame{}, err
	}
	avg := lum / uint64(ow*oh*3)
	return Frame{JPEG: buf.Bytes(), Black: avg < 6}, nil
}
