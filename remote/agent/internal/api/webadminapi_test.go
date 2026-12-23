package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

func TestWebAdminUsuarios(t *testing.T) {
	s, _, now := newTest(t)
	h := s.Handler()
	if c := anon(h, "GET", "/api/admin/users", "").Code; c != 401 {
		t.Fatalf("sem login: %d", c)
	}
	if c := do(h, "POST", "/api/admin/users", `{"name":"bia","password":"segredo2","role":"user"}`).Code; c != 204 {
		t.Fatalf("criar: %d", c)
	}
	if c := do(h, "POST", "/api/admin/users", `{"name":"bia","password":"segredo2"}`).Code; c != 400 {
		t.Fatalf("duplicado: %d", c)
	}
	*now = now.Add(1)
	do(h, "POST", "/api/admin/users", `{"name":"caio","password":"segredo3","role":"admin"}`)

	// usuario comum nao acessa
	btok, _ := s.Auth.Login("bia", "segredo2", "Firefox")
	req := httptest.NewRequest("GET", "/api/admin/users", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: btok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("comum: %d", rec.Code)
	}

	var us []auth.AdminUser
	json.Unmarshal(do(h, "GET", "/api/admin/users", "").Body.Bytes(), &us)
	if len(us) != 3 || us[0].Name != "ana" || !us[0].Root || us[2].Role != auth.Admin {
		t.Fatalf("lista: %+v", us)
	}
	if c := do(h, "DELETE", "/api/admin/users/ana", "").Code; c != 400 {
		t.Fatalf("excluir a si mesmo/root: %d", c)
	}
	if c := do(h, "POST", "/api/admin/users/ana/block", `{"blocked":true}`).Code; c != 400 {
		t.Fatalf("bloquear root: %d", c)
	}
	ctok, _ := s.Auth.Login("caio", "segredo3", "Firefox")
	req = httptest.NewRequest("POST", "/api/admin/users/caio/block", strings.NewReader(`{"blocked":true}`))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: ctok})
	rec = httptest.NewRecorder()
	if h.ServeHTTP(rec, req); rec.Code != 400 || s.Auth.IsBlocked("caio") {
		t.Fatalf("admin bloqueou a si mesmo: %d", rec.Code)
	}
	if c := do(h, "POST", "/api/admin/users/bia/block", `{"blocked":true}`).Code; c != 204 {
		t.Fatalf("bloquear: %d", c)
	}
	if _, ok := s.Auth.Check(btok); ok {
		t.Fatal("bloqueio deveria derrubar a sessao")
	}
	if !s.Auth.IsBlocked("bia") {
		t.Fatal("conta bloqueada nao pode receber notificacao")
	}
	do(h, "POST", "/api/admin/users/bia/block", `{"blocked":false}`)
	s.Auth.Login("bia", "segredo2", "Chrome")
	if w := do(h, "POST", "/api/admin/users/bia/disconnect", ""); !strings.Contains(w.Body.String(), `"revoked":1`) {
		t.Fatalf("desconectar: %s", w.Body)
	}
	var hist []auth.Access
	json.Unmarshal(do(h, "GET", "/api/admin/history", "").Body.Bytes(), &hist)
	if len(hist) < 2 || hist[0].Agent != "Chrome" {
		t.Fatalf("historico: %+v", hist)
	}
	var ses []auth.SessionInfo
	json.Unmarshal(do(h, "GET", "/api/admin/sessions", "").Body.Bytes(), &ses)
	if len(ses) == 0 {
		t.Fatal("sessoes vazias")
	}
	if c := do(h, "GET", "/api/admin/online", "").Code; c != 200 {
		t.Fatalf("online: %d", c)
	}
	if c := do(h, "DELETE", "/api/admin/users/bia", "").Code; c != 204 {
		t.Fatalf("excluir: %d", c)
	}
	if c := do(h, "DELETE", "/api/admin/users/zz", "").Code; c != 404 {
		t.Fatalf("inexistente: %d", c)
	}
}

// Outro admin tambem nao pode excluir o root.
func TestWebAdminRootProtegido(t *testing.T) {
	s, _, now := newTest(t)
	*now = now.Add(1)
	s.Auth.AddUser("caio", "segredo3", auth.Admin, false)
	tok, _ := s.Auth.Login("caio", "segredo3", "")
	req := httptest.NewRequest("DELETE", "/api/admin/users/ana", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "root") {
		t.Fatalf("root: %d %s", rec.Code, rec.Body)
	}
}
