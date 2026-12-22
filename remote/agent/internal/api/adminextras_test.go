package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

func TestModoConvidadoEAvisos(t *testing.T) {
	cfg, _ := settings.New("")
	s := &Server{Config: cfg}
	_ = cfg.Update(func(v *settings.Values) { v.Server.Guest = true; v.Server.Notify.Chat = "full" })
	user := auth.UserInfo{Name: "bia"}
	for path, want := range map[string]bool{"/api/input/key": false, "/api/cast/play": false, "/api/apps/x/open": false,
		"/api/apps/x/do": true, "/api/settings": true, "/api/exorcism": true} {
		if got := s.guestBlocks(httptest.NewRequest("POST", path, nil), user); got != want {
			t.Errorf("%s: bloqueia=%v, quero %v", path, got, want)
		}
	}
	if s.guestBlocks(httptest.NewRequest("POST", "/api/settings", nil), auth.UserInfo{Name: "root", Role: auth.Admin}) {
		t.Error("admin não pode ser barrado")
	}
	got := make(chan string, 4)
	s.Toast = func(title, msg string) { got <- title + "|" + msg }
	s.chatNotice("bia", "ana", "segredo") // privada: nunca na tela
	s.chatNotice("bia", "", "oi")
	if m := <-got; m != "Chat: bia|oi" {
		t.Errorf("aviso = %q", m)
	}
	_ = cfg.Update(func(v *settings.Values) { v.Server.Notify.Chat = "who" })
	s.chatNotice("bia", "", "oi")
	if m := <-got; m != "Chat|bia mandou mensagem" {
		t.Errorf("aviso = %q", m)
	}
}

// O painel esconde o que o modo convidado barra: /me diz se ele vale para esta pessoa.
func TestMeDizSeOConvidadoVale(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if err := s.Auth.AddUser("bia", "segredo2", auth.User, false); err != nil {
		t.Fatal(err)
	}
	_ = s.Config.Update(func(v *settings.Values) { v.Server.Guest = true })
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	for who, want := range map[string]string{testTok: `"guest":false`, tok: `"guest":true`} {
		req := httptest.NewRequest("GET", "/api/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: cookieName, Value: who})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("queria %s: %s", want, rec.Body)
		}
	}
}
