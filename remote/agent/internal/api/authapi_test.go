package api

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestRotasExigemLogin(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	for _, p := range []string{"/api/state", "/api/preview", "/api/users"} {
		if c := anon(h, "GET", p, "").Code; c != 401 {
			t.Errorf("%s sem login: %d", p, c)
		}
	}
	if c := anon(h, "GET", "/api/health", "").Code; c != 200 {
		t.Errorf("health deveria ser aberto: %d", c)
	}
	if c := anon(h, "GET", "/", "").Code; c != 200 {
		t.Errorf("painel deveria carregar: %d", c)
	}
}

func TestLoginCookieELimite(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	rec := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"segredo1"}`)
	if rec.Code != 204 || !strings.Contains(rec.Header().Get("Set-Cookie"), "HttpOnly") {
		t.Fatalf("login: %d %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
	for i := 0; i < 5; i++ {
		anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"x"}`)
	}
	if c := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"segredo1"}`).Code; c != 429 {
		t.Fatalf("deveria limitar apos 5 falhas: %d", c)
	}
}

func TestOrigemEstranhaBarrada(t *testing.T) {
	s, _, _ := newTest(t)
	req := httptest.NewRequest("POST", "/api/input/key", strings.NewReader(`{"key":"ok"}`))
	req.Header.Set("Origin", "http://malicioso.example")
	req.AddCookie(&http.Cookie{Name: cookieName, Value: testTok})
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("CSRF: %d", rec.Code)
	}
}

func TestParearPorCodigo(t *testing.T) {
	s, f, _ := newTest(t)
	h := s.Handler()
	if c := anon(h, "POST", "/api/auth/pair/start", "").Code; c != 200 {
		t.Fatalf("start: %d", c)
	}
	var am string
	for _, c := range f.History() {
		if strings.HasPrefix(c, "am start") {
			am = c
		}
	}
	// overlay (PairService), nunca uma activity por cima do app da frente
	if !strings.HasPrefix(am, "am start-foreground-service -n "+PairService) {
		t.Fatalf("QR deveria abrir no overlay: %q", am)
	}
	m := regexp.MustCompile(`--es code (\d{6})`).FindStringSubmatch(am)
	if m == nil {
		t.Fatalf("QR nao mostrado: %q", am)
	}
	rec := anon(h, "POST", "/api/auth/pair/users", `{"code":"`+m[1]+`"}`)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"ana"`) {
		t.Fatalf("admin nao pode aparecer na lista do QR: %d %s", rec.Code, rec.Body)
	}
	rec = anon(h, "POST", "/api/auth/pair/claim", `{"code":"`+m[1]+`","name":"ana"}`)
	if rec.Code == 204 {
		t.Fatal("admin entrou pelo QR sem senha")
	}
	rec = anon(h, "POST", "/api/auth/pair/claim", `{"code":"`+m[1]+`","name":"ana","password":"segredo1"}`)
	if rec.Code != 204 {
		t.Fatalf("claim com senha: %d %s", rec.Code, rec.Body)
	}
	var dev *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if strings.HasPrefix(c.Name, deviceCookie) {
			dev = c
		}
	}
	if dev == nil || !dev.HttpOnly {
		t.Fatal("aparelho nao lembrado")
	}
	// mesmo aparelho, novo QR: entra direto na mesma conta
	p := s.Auth.StartPairing()
	req := httptest.NewRequest("POST", "/api/auth/pair/users", strings.NewReader(`{"secret":"`+p.Secret+`"}`))
	req.AddCookie(dev)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), `"device":{"name":"ana"`) {
		t.Fatalf("aparelho: %s", w.Body)
	}
	req = httptest.NewRequest("POST", "/api/auth/pair/claim", strings.NewReader(`{"secret":"`+p.Secret+`","name":"ana"}`))
	req.AddCookie(dev)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatalf("aparelho lembrado: %d %s", w.Code, w.Body)
	}
}

func TestSoAdminGerenciaUsuarios(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if c := do(h, "POST", "/api/users", `{"name":"bia","password":"segredo2","role":"user","qr":true}`).Code; c != 201 {
		t.Fatalf("criar: %d", c)
	}
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	req := httptest.NewRequest("GET", "/api/users", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("usuario comum listou usuarios: %d", rec.Code)
	}
}
