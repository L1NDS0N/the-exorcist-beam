package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMidiaDoAparelho(t *testing.T) {
	s, _, now := newTest(t)
	var got []Popup
	s.Popup = func(_ context.Context, p Popup) error { got = append(got, p); return nil }
	h := s.Handler()
	var pic bytes.Buffer
	_ = png.Encode(&pic, image.NewGray(image.Rect(0, 0, 8, 8)))

	if c := anon(h, "POST", "/api/blob", pic.String()).Code; c != 401 {
		t.Fatalf("sem login: %d", c)
	}
	if c := do(h, "POST", "/api/blob", "<svg onload=alert(1)>").Code; c != 400 {
		t.Fatalf("tipo: %d", c)
	}
	if c := do(h, "POST", "/api/blob", strings.Repeat("x", 2<<20+1)).Code; c != 413 {
		t.Fatalf("tamanho: %d", c)
	}
	rec := do(h, "POST", "/api/blob", pic.String())
	var b struct{ URL, Kind string }
	json.Unmarshal(rec.Body.Bytes(), &b)
	if rec.Code != 200 || b.Kind != "img" {
		t.Fatalf("envio: %d %s", rec.Code, rec.Body)
	}
	if c := do(h, "POST", "/api/blob", pic.String()).Code; c != 200 { // imagem e som da mesma mensagem
		t.Fatalf("segundo envio seguido: %d", c)
	}
	if c := do(h, "POST", "/api/blob", pic.String()).Code; c != 429 {
		t.Fatalf("intervalo: %d", c)
	}
	// telao, convidado e o APK (servidor local) leem sem login, e nada fica em cache
	g := anon(h, "GET", b.URL, "")
	if g.Code != 200 || g.Header().Get("Content-Type") != "image/png" || g.Header().Get("Cache-Control") != "no-store" || g.Body.Len() != pic.Len() {
		t.Fatalf("leitura: %d %v", g.Code, g.Header())
	}
	req := httptest.NewRequest("GET", b.URL, nil) // o Safari so toca audio de quem responde por partes
	req.Header.Set("Range", "bytes=0-1")
	part := httptest.NewRecorder()
	if h.ServeHTTP(part, req); part.Code != 206 || part.Body.Len() != 2 {
		t.Fatalf("por partes: %d %d bytes", part.Code, part.Body.Len())
	}
	l := httptest.NewRecorder()
	if s.LocalHandler(nil).ServeHTTP(l, httptest.NewRequest("GET", b.URL, nil)); l.Code != 200 {
		t.Fatalf("servidor local: %d", l.Code)
	}
	if c := do(h, "POST", "/api/screen/message", `{"image":"`+b.URL+`","ttl":10}`).Code; c != 200 || len(got) != 1 || got[0].Image != b.URL {
		t.Fatalf("mensagem na tela: %d %+v", c, got)
	}
	*now = now.Add(time.Minute)
	if c := anon(h, "GET", b.URL, "").Code; c != 404 {
		t.Fatalf("venceu: %d", c)
	}
	if c := do(h, "POST", "/api/screen/message", `{"image":"`+b.URL+`","ttl":10}`).Code; c != 400 {
		t.Fatalf("mensagem com midia vencida: %d", c)
	}
}

func TestMidiaDoConvidadoSoNaSala(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if c := anon(h, "POST", "/api/games/room/"+newRoom(t, h)+"/blob", "x").Code; c != 401 {
		t.Fatalf("fora da sala: %d", c)
	}
}
