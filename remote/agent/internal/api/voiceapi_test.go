package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestVoiceTeclaEVolume(t *testing.T) {
	s, f, _ := newTest(t)
	f.Outputs["media volume --stream 3 --get"] = []byte("[v] stream:3 volume is 7 in range [0..15]\n")
	h := s.Handler()
	rec := do(h, "POST", "/api/voice", `{"text":"Pausar"}`)
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	if rec.Code != http.StatusOK || got["done"] != "Pausando" {
		t.Fatalf("pausar: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "POST", "/api/voice", `{"text":"volume 60"}`); rec.Code != http.StatusOK {
		t.Fatalf("volume: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "POST", "/api/voice", `{"text":"aumentar o volume"}`); rec.Code != http.StatusOK {
		t.Fatalf("volup: %d %s", rec.Code, rec.Body)
	}
	hist := strings.Join(f.History(), "\n")
	for _, want := range []string{"input keyevent 127", "media volume --stream 3 --set 9", "input keyevent 24"} {
		if !strings.Contains(hist, want) {
			t.Errorf("faltou %q em:\n%s", want, hist)
		}
	}
	if n := strings.Count(hist, "input keyevent 24"); n != 3 {
		t.Errorf("aumentar o volume deveria tocar 3x, tocou %d", n)
	}
}

func TestVoiceNaoEntendeuDizOQueTentar(t *testing.T) {
	s, f, _ := newTest(t)
	rec := do(s.Handler(), "POST", "/api/voice", `{"text":"qual a previsão do tempo"}`)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "abrir Prime") {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if len(f.History()) != 0 {
		t.Fatalf("frase não entendida não pode rodar nada: %v", f.History())
	}
}

func TestVoiceExigeLogin(t *testing.T) {
	s, _, _ := newTest(t)
	if rec := anon(s.Handler(), "POST", "/api/voice", `{"text":"pausar"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem login deveria ser 401, veio %d", rec.Code)
	}
}
