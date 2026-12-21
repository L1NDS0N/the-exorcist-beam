package preview

import (
	"bytes"
	"encoding/binary"
	"image/jpeg"
	"testing"
)

func raw(w, h, hdr int, fill func(x, y int) (byte, byte, byte)) []byte {
	b := make([]byte, hdr+w*h*4)
	binary.LittleEndian.PutUint32(b[0:], uint32(w))
	binary.LittleEndian.PutUint32(b[4:], uint32(h))
	binary.LittleEndian.PutUint32(b[8:], 1)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := hdr + (y*w+x)*4
			b[i], b[i+1], b[i+2] = fill(x, y)
			b[i+3] = 255
		}
	}
	return b
}

func TestFromRawReduzECodifica(t *testing.T) {
	r := raw(1024, 600, 16, func(x, y int) (byte, byte, byte) { return 240, 112, 58 })
	f, err := FromRaw(r, 320, 70)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(f.JPEG))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() > 320 || b.Dx() < 250 {
		t.Fatalf("largura %d fora do esperado", b.Dx())
	}
	if f.Black {
		t.Fatal("imagem laranja marcada como preta")
	}
	if len(f.JPEG) > 30_000 {
		t.Fatalf("JPEG grande demais: %d bytes", len(f.JPEG))
	}
}

func TestFromRawDetectaPreto(t *testing.T) {
	f, err := FromRaw(raw(64, 32, 12, func(x, y int) (byte, byte, byte) { return 0, 0, 0 }), 320, 70)
	if err != nil || !f.Black {
		t.Fatalf("esperava preto (DRM), got black=%v err=%v", f.Black, err)
	}
}

func TestFromRawFormatoInvalido(t *testing.T) {
	if _, err := FromRaw([]byte{1, 2, 3}, 320, 70); err != ErrFormat {
		t.Fatalf("got %v", err)
	}
	bad := raw(10, 10, 16, func(x, y int) (byte, byte, byte) { return 1, 1, 1 })
	if _, err := FromRaw(bad[:len(bad)-7], 320, 70); err != ErrFormat {
		t.Fatalf("tamanho inconsistente deveria falhar, got %v", err)
	}
}
