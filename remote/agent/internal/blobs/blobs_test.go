package blobs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"testing"
	"time"
)

func pic(side int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, side, side)))
	return b.Bytes()
}

func wav(seconds int) []byte {
	const rate = 8000
	n := rate * 2 * seconds
	b := make([]byte, 44+n)
	le := binary.LittleEndian
	copy(b, "RIFF")
	le.PutUint32(b[4:], uint32(36+n))
	copy(b[8:], "WAVEfmt ")
	le.PutUint32(b[16:], 16)
	le.PutUint16(b[20:], 1)
	le.PutUint16(b[22:], 1)
	le.PutUint32(b[24:], rate)
	le.PutUint32(b[28:], rate*2)
	le.PutUint16(b[32:], 2)
	le.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	le.PutUint32(b[40:], uint32(n))
	return b
}

func TestConfereOConteudo(t *testing.T) {
	now := time.Unix(0, 0)
	s := &Store{Now: func() time.Time { return now }}
	for name, bad := range map[string][]byte{
		"html": []byte("<html><script>alert(1)</script></html>"), "svg": []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"),
		"vazio": nil, "imagem enorme": pic(maxSide + 1), "som longo": wav(17), "wav cortado": wav(2)[:500],
	} {
		if _, _, err := s.Put("ana", bad); !errors.Is(err, ErrType) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, _, err := s.Put("ana", make([]byte, MaxBytes+1)); !errors.Is(err, ErrBig) {
		t.Error(err)
	}
	u, kind, err := s.Put("ana", pic(8))
	if err != nil || kind != "img" || !s.OK("img", u) || s.OK("sound", u) || s.OK("img", "https://x"+u) {
		t.Fatal(u, kind, err)
	}
	if u, kind, err = s.Put("ana", wav(15)); err != nil || kind != "sound" || !s.OK("sound", u) {
		t.Fatal(u, kind, err)
	}
	now = now.Add(TTL)
	if s.OK("sound", u) || len(s.live) != 0 {
		t.Fatal("deveria ter sumido")
	}
}

func TestWebP(t *testing.T) {
	b := make([]byte, 30)
	copy(b, "RIFF")
	copy(b[8:], "WEBPVP8X")
	b[24], b[25], b[27] = 0xff, 0x01, 0x0f // 512 x 16
	if w, h, ok := webpSize(b); !ok || w != 512 || h != 16 {
		t.Fatal(w, h, ok)
	}
}

func TestLimites(t *testing.T) {
	now := time.Unix(0, 0)
	s := &Store{Now: func() time.Time { return now }}
	done, err := s.Begin("ana")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Begin("ana"); !errors.Is(err, ErrWait) {
		t.Fatal("um envio por vez", err)
	}
	s.Put("ana", pic(4))
	done()
	done, err = s.Begin("ana") // imagem e som da mesma mensagem vao em seguida
	if err != nil {
		t.Fatal("o som logo depois da imagem", err)
	}
	s.Put("ana", wav(1))
	done()
	if _, err := s.Begin("ana"); !errors.Is(err, ErrWait) {
		t.Fatal("intervalo entre envios", err)
	}
	now = now.Add(window)
	for range maxLive - 2 {
		s.Put("bia", pic(4))
	}
	if _, err := s.Begin("ana"); !errors.Is(err, ErrBusy) {
		t.Fatal("cheio", err)
	}
	now = now.Add(minKeep)
	if _, err := s.Begin("ana"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Put("ana", pic(4)); err != nil || len(s.live) != maxLive {
		t.Fatal("o mais antigo da lugar", err, len(s.live))
	}
}
