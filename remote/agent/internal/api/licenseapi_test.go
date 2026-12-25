package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/license"
)

func TestLicencaDeApoiador(t *testing.T) {
	s, _, _ := newTest(t)
	key, sign := license.Sim()
	s.License = license.New("", key)
	h := s.Handler()
	body := func(p license.Purchase) string { b, _ := json.Marshal(p); return string(b) }

	if c := anon(h, "POST", "/api/license", body(sign(license.SimData()))).Code; c != 401 {
		t.Fatalf("sem login: %d", c)
	}
	p := sign(license.SimData())
	p.Signature = "AAAA"
	if r := do(h, "POST", "/api/license", body(p)); r.Code != 400 {
		t.Fatalf("assinatura falsa: %d %s", r.Code, r.Body)
	}
	if r := do(h, "GET", "/api/license", ""); !strings.Contains(r.Body.String(), `"supporter":false`) {
		t.Fatalf("antes: %s", r.Body)
	}
	if r := do(h, "POST", "/api/license", body(sign(license.SimData()))); r.Code != 200 || !strings.Contains(r.Body.String(), `"supporter":true`) {
		t.Fatalf("compra: %d %s", r.Code, r.Body)
	}
}

func TestAdiarAvisoSoAdmin(t *testing.T) {
	s, _, _ := newTest(t)
	key, _ := license.Sim()
	s.License = license.New("", key)
	h := s.Handler()
	admin := testTok
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	testTok, _ = s.Auth.Login("bia", "segredo2", "")
	if c := do(h, "POST", "/api/admin/license/snooze", "").Code; c != 403 {
		t.Fatalf("usuario comum adiou: %d", c)
	}
	testTok = admin
	if r := do(h, "POST", "/api/admin/license/snooze", ""); r.Code != 200 || !strings.Contains(r.Body.String(), `"snoozed":true`) {
		t.Fatalf("admin: %d %s", r.Code, r.Body)
	}
}

func TestSemLojaNadaMuda(t *testing.T) {
	s, _, _ := newTest(t)
	if r := do(s.Handler(), "GET", "/api/license", ""); r.Code != 200 || !strings.Contains(r.Body.String(), `"enabled":false`) {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
}
