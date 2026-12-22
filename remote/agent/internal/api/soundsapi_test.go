package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"
)

func TestSonsBuscaAutenticada(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<div class="instant"><button onclick="play('/media/sounds/a.mp3', 'l', 'a')"></button><a class="instant-link link-secondary">Rapaz</a></div>`))
	}))
	defer site.Close()
	s, _, _ := newTest(t)
	s.Sounds = sounds.New()
	s.Sounds.Base = site.URL
	h := s.Handler()
	if code := anon(h, "GET", "/api/sounds/search?q=rapaz", "").Code; code != 401 {
		t.Fatalf("sem login: %d", code)
	}
	rec := do(h, "GET", "/api/sounds/search?q=rapaz", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"title":"Rapaz"`) || !strings.Contains(rec.Body.String(), "https://www.myinstants.com/media/sounds/a.mp3") {
		t.Fatalf("busca: %d %s", rec.Code, rec.Body)
	}
	room := "/api/games/room/" + newRoom(t, h)
	if code := anon(h, "GET", room+"/sounds?q=x", "").Code; code != 401 {
		t.Fatalf("convidado fora da sala: %d", code)
	}
}
