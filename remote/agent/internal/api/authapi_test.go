package api

import (
	"fmt"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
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
	rec := anon(h, "POST", "/api/auth/login", anaQR(s))
	if rec.Code != 204 || !strings.Contains(rec.Header().Get("Set-Cookie"), "HttpOnly") {
		t.Fatalf("login: %d %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
	for i := 0; i < 5; i++ {
		anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"x"}`)
	}
	if c := anon(h, "POST", "/api/auth/login", anaQR(s)).Code; c != 429 {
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
	// QR sozinho nao entra, nem lista contas
	if b := anon(h, "POST", "/api/auth/pair/users", `{"code":"`+m[1]+`"}`).Body.String(); strings.Contains(b, "ana") {
		t.Fatalf("pair/users ainda lista contas: %s", b)
	}
	rec := anon(h, "POST", "/api/auth/pair/claim", `{"code":"`+m[1]+`","name":"ana"}`)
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
	send := func(url, body string, c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", url, strings.NewReader(body))
		if c != nil {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	// aparelho lembrado: pula so o QR, a senha continua obrigatoria
	if w := send("/api/auth/login", `{"name":"ana","password":"errada"}`, dev); w.Code != 401 {
		t.Fatalf("aparelho lembrado sem senha: %d", w.Code)
	}
	if w := send("/api/auth/login", `{"name":"ana","password":"segredo1"}`, dev); w.Code != 204 {
		t.Fatalf("aparelho lembrado: %d %s", w.Code, w.Body)
	}
	// a lista do aparelho mostra so quem passou por ele
	req := httptest.NewRequest("GET", "/api/auth/device", nil)
	req.AddCookie(dev)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), `"name":"ana"`) {
		t.Fatalf("contas do aparelho: %s", w.Body)
	}
	if b := anon(h, "GET", "/api/auth/device", "").Body.String(); strings.TrimSpace(b) != "[]" {
		t.Fatalf("aparelho desconhecido viu contas: %s", b)
	}
}

// Admin num aparelho novo: senha certa nao basta (428), e erros nunca revelam se a conta existe.
func TestLoginDoisFatores(t *testing.T) {
	s, _, now := newTest(t)
	h := s.Handler()
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	errada := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"errada"}`)
	ninguem := anon(h, "POST", "/api/auth/login", `{"name":"ninguem","password":"errada"}`)
	if errada.Code != 401 || ninguem.Code != 401 || errada.Body.String() != ninguem.Body.String() {
		t.Fatalf("enumeracao: %d %q / %d %q", errada.Code, errada.Body, ninguem.Code, ninguem.Body)
	}
	for _, n := range []string{"ana", "bia"} {
		pass := map[string]string{"ana": "segredo1", "bia": "segredo2"}[n]
		rec := anon(h, "POST", "/api/auth/login", `{"name":"`+n+`","password":"`+pass+`"}`)
		if rec.Code != 428 || len(rec.Result().Cookies()) > 0 {
			t.Fatalf("%s entrou sem QR: %d", n, rec.Code)
		}
		p := s.Auth.StartPairing()
		if c := anon(h, "POST", "/api/auth/login", `{"name":"`+n+`","password":"x`+pass+`","secret":"`+p.Secret+`"}`).Code; c != 401 {
			t.Fatalf("%s: QR com senha errada: %d", n, c)
		}
		if c := anon(h, "POST", "/api/auth/login", `{"name":"`+n+`","password":"`+pass+`","code":"`+wrongCode(p.Code)+`"}`).Code; c != 401 {
			t.Fatalf("%s: codigo errado: %d", n, c)
		}
		if c := anon(h, "POST", "/api/auth/login", `{"name":"`+n+`","password":"`+pass+`","code":"`+p.Code+`"}`).Code; c != 204 {
			t.Fatalf("%s: senha + codigo: %d", n, c)
		}
		*now = now.Add(6 * time.Minute) // zera o limite por IP
	}
	// limite por conta, mesmo trocando de IP
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"name":"bia","password":"errada"}`))
		req.RemoteAddr = fmt.Sprintf("10.0.0.%d:1", i+10)
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"name":"bia","password":"segredo2"}`))
	req.RemoteAddr = "10.0.0.99:1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 428 { // nem a senha certa e conferida: so com o codigo da tela
		t.Fatalf("limite por conta: %d", w.Code)
	}
}

// Errar a senha de proposito nao tranca o dono, nem no aparelho lembrado nem com o codigo da tela.
func TestTentativasDosOutrosNaoTrancamOdono(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	post := func(ip, body string, cks ...*http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
		req.RemoteAddr = ip + ":1"
		for _, c := range cks {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	p := s.Auth.StartPairing()
	first := post("10.0.0.1", `{"name":"ana","password":"segredo1","secret":"`+p.Secret+`"}`)
	if first.Code != 204 {
		t.Fatalf("primeira entrada: %d", first.Code)
	}
	for i := range 8 {
		post(fmt.Sprintf("10.0.1.%d", i), `{"name":"ana","password":"errada"}`)
	}
	if c := post("10.0.0.1", `{"name":"ana","password":"segredo1"}`, first.Result().Cookies()...).Code; c != 204 {
		t.Fatalf("aparelho lembrado: %d", c)
	}
	certa, errada := post("10.0.0.2", `{"name":"ana","password":"segredo1"}`), post("10.0.0.3", `{"name":"ana","password":"errada"}`)
	if certa.Code != 428 || errada.Code != 428 {
		t.Fatalf("sem codigo nao pode revelar a senha: %d %d", certa.Code, errada.Code)
	}
	p = s.Auth.StartPairing()
	for range 5 { // codigo errado com a conta no limite nao queima o da tela
		if c := post("10.0.0.4", `{"name":"ana","password":"segredo1","code":"`+wrongCode(p.Code)+`"}`).Code; c != 401 {
			t.Fatalf("codigo errado: %d", c)
		}
	}
	if c := post("10.0.0.4", `{"name":"ana","password":"segredo1","code":"`+p.Code+`"}`).Code; c != 429 {
		t.Fatalf("limite por IP: %d", c)
	}
	if c := post("10.0.0.2", `{"name":"ana","password":"segredo1","code":"`+p.Code+`"}`).Code; c != 204 {
		t.Fatalf("senha + codigo no aparelho novo: %d", c)
	}
}

// Pedir o QR sem parar nao troca o codigo que alguem esta digitando e para no limite do IP.
func TestPedidoDeCodigoNaoTrocaOdaTela(t *testing.T) {
	s, f, now := newTest(t)
	s.PairEvery = 5 * time.Second
	h := s.Handler()
	start := func(ip string) int {
		req := httptest.NewRequest("POST", "/api/auth/pair/start", nil)
		req.RemoteAddr = ip + ":1"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	if c := start("10.0.0.1"); c != 200 {
		t.Fatal(c)
	}
	p, ok := s.Auth.CurrentPairing(0)
	shows := func() (n int) {
		for _, c := range f.History() {
			if strings.Contains(c, PairService) {
				n++
			}
		}
		return
	}
	before := shows()
	if c := start("10.0.0.2"); c != 200 || shows() != before {
		t.Fatalf("pedido logo em seguida: %d, telas %d -> %d", c, before, shows())
	}
	for range 4 {
		*now = now.Add(6 * time.Second)
		if c := start("10.0.0.2"); c != 200 {
			t.Fatal(c)
		}
	}
	if c := start("10.0.0.2"); c != 429 {
		t.Fatalf("limite por IP: %d", c)
	}
	if q, _ := s.Auth.CurrentPairing(0); !ok || q.Code != p.Code {
		t.Fatal("o codigo da tela mudou")
	}
	if c := start("10.0.0.3"); c != 200 && c != 429 {
		t.Fatal(c)
	}
	*now = now.Add(80 * time.Second) // faltam menos de 30 s: agora sim um novo
	if c := start("10.0.0.3"); c != 200 {
		t.Fatal(c)
	}
	if q, _ := s.Auth.CurrentPairing(0); q.Code == p.Code && q.Secret == p.Secret {
		t.Fatal("deveria gerar um codigo novo perto do fim")
	}
}

func wrongCode(c string) string {
	if c == "000000" {
		return "111111"
	}
	return "000000"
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
