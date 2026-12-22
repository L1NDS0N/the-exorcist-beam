package api

import (
	"net/http/httptest"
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
