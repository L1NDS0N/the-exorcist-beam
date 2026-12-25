package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/cast"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

func TestFimDaMidiaSoNoServidorLocal(t *testing.T) {
	s, _, _ := newTest(t)
	started := 0
	s.Cast = &cast.Caster{Dir: t.TempDir(), Run: func(_ context.Context, n string, _ ...string) ([]byte, error) {
		if n == "am" {
			started++
		}
		return nil, nil
	}}
	a, _ := s.Cast.AddLink("https://exemplo.com/a.mp4", "")
	b, _ := s.Cast.AddLink("https://exemplo.com/b.mp4", "")
	send := func(h http.Handler, tok, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	cur := func() int { _, i := s.Cast.Queue(); return i }
	pub, local, body := s.Handler(), s.LocalHandler(nil), `{"id":"`+a.ID+`"}`

	send(pub, testTok, "/player/ended", body)
	if cur() != 0 {
		t.Fatal("o servidor da rede aceitou o aviso do player")
	}
	if r := send(pub, testTok, "/api/cast/auto", `{"on":false}`); r.Code != http.StatusNoContent || s.Cast.Auto() {
		t.Fatal("nao desligou", r.Code)
	}
	if r := send(local, "", "/player/ended", body); r.Code != http.StatusNoContent || cur() != 0 {
		t.Fatal("andou desligado", r.Code)
	}
	send(pub, testTok, "/api/cast/auto", `{"on":true}`)
	if r := send(local, "", "/player/ended", body); r.Code != 200 || !strings.Contains(r.Body.String(), b.ID) || !strings.Contains(r.Body.String(), "b.mp4") || cur() != 1 {
		t.Fatal(r.Code, r.Body, cur())
	}
	if r := send(local, "", "/player/ended", body); r.Code != http.StatusNoContent || cur() != 1 {
		t.Fatal("aviso repetido andou de novo", r.Code)
	}
	if started != 0 {
		t.Fatal("o avanco abriu uma tela: acenderia a luz apagada")
	}
}

func TestSequenciaSegueAsRegrasDaMidia(t *testing.T) {
	s, _, _ := newTest(t)
	s.Cast = &cast.Caster{Dir: t.TempDir()}
	h := s.Handler()
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	set := func(guest, ro bool) int {
		_ = s.Config.Update(func(v *settings.Values) { v.Server.Guest, v.Server.ReadOnly = guest, ro })
		req := httptest.NewRequest("POST", "/api/cast/auto", strings.NewReader(`{"on":true}`))
		req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := set(true, false); c != http.StatusNoContent {
		t.Error("o convidado usa a midia", c)
	}
	if c := set(false, true); c != http.StatusForbidden {
		t.Error("so-leitura devia barrar", c)
	}
}
