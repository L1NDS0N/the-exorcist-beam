package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

// signupTest guarda o ultimo aviso mostrado no projetor (com o codigo).
type shown struct {
	mu  sync.Mutex
	a   guard.Alert
	img []byte
	ch  chan guard.Result
}

func newSignup(t *testing.T) (*Server, http.Handler, *shown, *time.Time) {
	s, _, now := newTest(t)
	sh := &shown{ch: make(chan guard.Result, 1)}
	s.Ask = func(ctx context.Context, a guard.Alert, img []byte) (guard.Result, error) {
		sh.mu.Lock()
		sh.a, sh.img = a, img
		sh.mu.Unlock()
		select {
		case r := <-sh.ch:
			return r, nil
		case <-ctx.Done():
			return guard.Result{Button: -1}, nil
		}
	}
	return s, s.Handler(), sh, now
}

func ipReq(h http.Handler, ip, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", url, strings.NewReader(body))
	req.RemoteAddr = ip + ":1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func (sh *shown) code(t *testing.T) string {
	t.Helper()
	for i := 0; i < 200; i++ {
		sh.mu.Lock()
		m := sh.a.Message
		sh.mu.Unlock()
		if strings.HasPrefix(m, "Código: ") {
			return strings.ReplaceAll(m[len("Código: "):len("Código: ")+7], " ", "")
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("o aviso nao apareceu no projetor")
	return ""
}

func startID(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if rec.Code != 200 {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	var r struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &r)
	return r.ID
}

func TestSignupCriaUsuarioComumComCodigo(t *testing.T) {
	s, h, sh, _ := newSignup(t)
	id := startID(t, ipReq(h, "10.0.0.2", "/api/auth/signup/start", `{"name":"bia","password":"segredo9"}`))
	code := sh.code(t)
	if len(code) != 6 || !sh.a.Square || !sh.a.NoFocus || len(sh.img) == 0 || !strings.Contains(sh.a.Title, "bia") {
		t.Fatalf("aviso: %+v (img %d)", sh.a, len(sh.img))
	}
	if _, ok := s.Auth.GoogleUser("x"); ok || s.Auth.Verify("bia", "segredo9") {
		t.Fatal("a conta nao pode existir antes da confirmacao")
	}
	rec := ipReq(h, "10.0.0.2", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Set-Cookie"), cookieName) {
		t.Fatalf("confirm: %d %s", rec.Code, rec.Body)
	}
	if !s.Auth.Verify("bia", "segredo9") {
		t.Fatal("senha nao gravada com o hash")
	}
	for _, u := range s.Auth.Users() {
		if u.Name == "bia" && u.Role != auth.User {
			t.Fatalf("conta nova deveria ser usuario comum: %v", u.Role)
		}
	}
	// reuso do mesmo codigo
	if rec := ipReq(h, "10.0.0.2", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`); rec.Code != http.StatusGone {
		t.Fatalf("codigo reaproveitado: %d", rec.Code)
	}
}

func TestSignupPeloSegredoDoQR(t *testing.T) {
	s, h, sh, _ := newSignup(t)
	startID(t, ipReq(h, "10.0.0.3", "/api/auth/signup/start", `{"name":"caio","password":"segredo9"}`))
	sh.code(t)
	s.signup.mu.Lock()
	sec := s.signup.pending.secret
	s.signup.mu.Unlock()
	if rec := ipReq(h, "10.0.0.3", "/api/auth/signup/confirm", `{"secret":"`+sec+`"}`); rec.Code != 200 {
		t.Fatalf("qr: %d %s", rec.Code, rec.Body)
	}
}

func TestSignupCodigoErradoCancelaDepoisDePoucasTentativas(t *testing.T) {
	s, h, sh, _ := newSignup(t)
	id := startID(t, ipReq(h, "10.0.0.4", "/api/auth/signup/start", `{"name":"davi","password":"segredo9"}`))
	code := sh.code(t)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	var last int
	for i := 0; i < signupTries; i++ {
		// IPs diferentes para nao cair no limite de login por IP
		last = ipReq(h, "10.1.0."+string(rune('1'+i)), "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+wrong+`"}`).Code
	}
	if last != http.StatusGone {
		t.Fatalf("depois de %d erros o pedido deveria cair: %d", signupTries, last)
	}
	if rec := ipReq(h, "10.0.0.9", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`); rec.Code == 200 {
		t.Fatal("codigo certo aceito depois de cancelado")
	}
	if s.Auth.Verify("davi", "segredo9") {
		t.Fatal("conta criada")
	}
}

func TestSignupExpiraEmDoisMinutos(t *testing.T) {
	_, h, sh, now := newSignup(t)
	id := startID(t, ipReq(h, "10.0.0.5", "/api/auth/signup/start", `{"name":"eva","password":"segredo9"}`))
	code := sh.code(t)
	*now = now.Add(signupTTL + time.Second)
	if rec := ipReq(h, "10.0.0.5", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`); rec.Code != http.StatusGone {
		t.Fatalf("expirado: %d", rec.Code)
	}
}

func TestSignupLimitePorIPEUmPorVez(t *testing.T) {
	s, h, _, now := newSignup(t)
	startID(t, ipReq(h, "10.0.0.6", "/api/auth/signup/start", `{"name":"fabi","password":"segredo9"}`))
	if rec := ipReq(h, "10.0.0.7", "/api/auth/signup/start", `{"name":"gil","password":"segredo9"}`); rec.Code != http.StatusConflict {
		t.Fatalf("segundo pedido simultaneo: %d", rec.Code)
	}
	for i := 0; i < signupPerMin; i++ {
		ipReq(h, "10.0.0.8", "/api/auth/signup/cancel", `{}`)
		s.signup.mu.Lock()
		s.signup.pending = nil
		s.signup.mu.Unlock()
		ipReq(h, "10.0.0.8", "/api/auth/signup/start", `{"name":"hugo","password":"segredo9"}`)
	}
	s.signup.mu.Lock()
	s.signup.pending = nil
	s.signup.mu.Unlock()
	if rec := ipReq(h, "10.0.0.8", "/api/auth/signup/start", `{"name":"hugo","password":"segredo9"}`); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("limite por IP: %d", rec.Code)
	}
	*now = now.Add(61 * time.Second)
	if rec := ipReq(h, "10.0.0.8", "/api/auth/signup/start", `{"name":"hugo","password":"segredo9"}`); rec.Code != 200 {
		t.Fatalf("depois de 1 min: %d %s", rec.Code, rec.Body)
	}
}

func TestSignupValidaEDesligado(t *testing.T) {
	s, h, _, _ := newSignup(t)
	if rec := ipReq(h, "10.0.0.10", "/api/auth/signup/start", `{"name":"ana","password":"segredo9"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("nome existente: %d", rec.Code)
	}
	if rec := ipReq(h, "10.0.0.10", "/api/auth/signup/start", `{"name":"ivo","password":"123"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("senha fraca: %d", rec.Code)
	}
	v := s.Config.Get()
	v.Server.SelfSignup = false
	s.Config.Set(v)
	if rec := ipReq(h, "10.0.0.11", "/api/auth/signup/start", `{"name":"ivo","password":"segredo9"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("desligado: %d", rec.Code)
	}
	var log struct {
		Enabled bool
		Log     []SignupEvent
	}
	json.Unmarshal(do(h, "GET", "/api/admin/signups", "").Body.Bytes(), &log)
	if log.Enabled {
		t.Fatal("admin deveria ver desligado")
	}
	if rec := anon(h, "GET", "/api/admin/signups", ""); rec.Code == 200 {
		t.Fatal("log aberto sem login")
	}
	_ = settings.Values{}
}

func TestSignupAparelhoNovoNaContaExistente(t *testing.T) {
	s, h, sh, _ := newSignup(t)
	if rec := ipReq(h, "10.0.0.12", "/api/auth/signup/start", `{"name":"ana","password":"errada","device":true}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada: %d", rec.Code)
	}
	id := startID(t, ipReq(h, "10.0.0.12", "/api/auth/signup/start", `{"name":"ana","password":"segredo1","device":true}`))
	code := sh.code(t)
	if rec := ipReq(h, "10.0.0.12", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`); rec.Code != 200 {
		t.Fatalf("aparelho: %d %s", rec.Code, rec.Body)
	}
	for _, u := range s.Auth.Users() {
		if u.Name == "ana" && u.Role != auth.Admin {
			t.Fatal("o papel da conta existente nao pode mudar")
		}
	}
}

func TestSignupRecusarNoProjetor(t *testing.T) {
	s, h, sh, _ := newSignup(t)
	id := startID(t, ipReq(h, "10.0.0.13", "/api/auth/signup/start", `{"name":"juca","password":"segredo9"}`))
	code := sh.code(t)
	sh.ch <- guard.Result{Button: 0}
	for i := 0; i < 200; i++ {
		s.signup.mu.Lock()
		p := s.signup.pending
		s.signup.mu.Unlock()
		if p == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if rec := ipReq(h, "10.0.0.13", "/api/auth/signup/confirm", `{"id":"`+id+`","code":"`+code+`"}`); rec.Code == 200 {
		t.Fatal("aceito depois de recusado")
	}
}

func TestAdminDesligaOAutocadastro(t *testing.T) {
	s, h, _, _ := newSignup(t)
	if c := do(h, "POST", "/api/admin/signups", `{"enabled":false}`).Code; c != 204 || s.Config.Get().Server.SelfSignup {
		t.Fatal("deveria desligar", c)
	}
	if c := ipReq(h, "10.0.0.9", "/api/auth/signup/start", `{"name":"bia","password":"segredo2"}`).Code; c != 403 {
		t.Fatal("pedido com o autocadastro desligado", c)
	}
	if c := do(h, "POST", "/api/admin/signups", `{"enabled":true}`).Code; c != 204 || !s.Config.Get().Server.SelfSignup {
		t.Fatal("deveria ligar", c)
	}
	_ = s.Auth.AddUser("caio", "segredo3", auth.User, false)
	tok, _ := s.Auth.Login("caio", "segredo3", "")
	req := httptest.NewRequest("POST", "/api/admin/signups", strings.NewReader(`{"enabled":false}`))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	if h.ServeHTTP(rec, req); rec.Code != 403 || !s.Config.Get().Server.SelfSignup {
		t.Fatal("usuario comum mudou o autocadastro", rec.Code)
	}
}
