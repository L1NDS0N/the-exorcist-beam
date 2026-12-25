package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

// Tabela de rotas: admin = usuario comum recebe 403 no guard, antes do handler.
var routeRoles = []struct {
	method, path string
	admin        bool
}{
	{"GET", "/api/procs", true},
	{"POST", "/api/admin/procs/123/kill", true},
	{"GET", "/api/admin/logs", true},
	{"GET", "/api/logs", true},
	{"POST", "/api/logs/clear", true},
	{"GET", "/api/telemetry", true},
	{"POST", "/api/telemetry/ack", true},
	{"GET", "/api/apps/manage", true},
	{"GET", "/api/apps/com.x/version", true},
	{"POST", "/api/apps/com.x/do", true},
	{"POST", "/api/apps/upload", true},
	{"GET", "/api/store/search", true},
	{"POST", "/api/store/install", true},
	{"GET", "/api/exorcism", true},
	{"POST", "/api/exorcism", true},
	{"GET", "/api/assistant/tools", true},
	{"POST", "/api/assistant/tool", true},
	{"PUT", "/api/settings", true},
	{"GET", "/api/cert", true},
	{"POST", "/api/cert/renew", true},
	{"PUT", "/api/audio", true},
	{"GET", "/api/users", true},
	{"POST", "/api/users", true},
	{"GET", "/api/admin/users", true},
	{"GET", "/api/admin/sessions", true},
	{"GET", "/api/admin/signups", true},

	{"GET", "/api/state", false},
	{"GET", "/api/summary", false},
	{"GET", "/api/settings", false},
	{"GET", "/api/audio", false},
	{"GET", "/api/apps", false},
	{"POST", "/api/apps/com.x/open", false},
	{"GET", "/api/apps/com.x/icon", false},
	{"POST", "/api/input/key", false},
	{"GET", "/api/games", false},
	{"GET", "/api/me/profile", false},
	{"GET", "/api/schedule", false},
	{"GET", "/api/cast", false},
	{"POST", "/api/cast/auto", false},
}

func TestAdminRouteTabela(t *testing.T) {
	for _, r := range routeRoles {
		if got := adminRoute(r.method, r.path); got != r.admin {
			t.Errorf("%s %s: admin=%v, esperado %v", r.method, r.path, got, r.admin)
		}
	}
}

func TestUsuarioComumBarradoNasRotasDeAdmin(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	for _, r := range routeRoles {
		if !r.admin {
			continue
		}
		req := httptest.NewRequest(r.method, r.path, strings.NewReader(`{}`))
		req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: usuario comum recebeu %d", r.method, r.path, rec.Code)
		}
	}
	req := httptest.NewRequest("GET", "/api/summary", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ramPct") {
		t.Fatalf("resumo: %d %s", rec.Code, rec.Body.String())
	}
}
