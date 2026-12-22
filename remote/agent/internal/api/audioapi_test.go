package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

func TestAudioProfile(t *testing.T) {
	s, f, _ := newTest(t)
	h := s.Handler()
	if rec := do(h, "GET", "/api/audio", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"profile":"off"`) {
		t.Fatalf("padrao: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "PUT", "/api/audio", `{"profile":"bass"}`); rec.Code != 400 {
		t.Fatalf("perfil invalido: %d", rec.Code)
	}
	rec := do(h, "PUT", "/api/audio", `{"profile":"custom","bands":[-20,3,0,2,4],"pre":2}`)
	if rec.Code != 200 {
		t.Fatalf("custom: %d %s", rec.Code, rec.Body)
	}
	a := s.Config.Get().Audio
	if a.Profile != "custom" || a.Bands[0] != -12 || len(a.Bands) != 7 || a.Pre != 2 {
		t.Fatalf("salvo: %+v", a)
	}
	hist := strings.Join(f.History(), "\n")
	if !strings.Contains(hist, EqService) || !strings.Contains(hist, "-12.0,3.0,0.0,2.0,4.0,0.0,0.0") {
		t.Fatalf("nao enviou ao projetor: %s", hist)
	}
	// PUT /api/settings nao apaga o perfil
	if rec := do(h, "PUT", "/api/settings", `{"talk":{"users":true}}`); rec.Code != 200 || s.Config.Get().Audio.Profile != "custom" {
		t.Fatalf("settings apagou o som: %d %+v", rec.Code, s.Config.Get().Audio)
	}
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	req := httptest.NewRequest("PUT", "/api/audio", strings.NewReader(`{"profile":"loud"}`))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != 403 || s.Config.Get().Audio.Profile != "custom" {
		t.Fatalf("usuario comum alterou: %d", rr.Code)
	}
}
