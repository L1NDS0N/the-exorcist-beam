package api

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// Dezenas de senhas ao mesmo tempo nao podem passar pelo limite de 5 por IP.
func TestLimiteDeLoginEmParalelo(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	var tried atomic.Int32
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"x"}`).Code == 401 {
				tried.Add(1)
			}
		})
	}
	wg.Wait()
	if n := tried.Load(); n != 5 {
		t.Fatalf("senhas conferidas em paralelo: %d (limite 5)", n)
	}
}

func TestSenhaCertaNaoGastaTentativa(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	for i := range 8 {
		if c := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"segredo1"}`).Code; c != 428 { // senha conferida; falta o QR
			t.Fatalf("login %d: %d", i+1, c)
		}
	}
}

func TestQRNaoApontaParaOutroSite(t *testing.T) {
	s, _, _ := newTest(t)
	s.Addr = ":8300"
	ips := []net.IP{net.ParseIP("192.168.0.9")}
	for host, want := range map[string]string{
		"192.168.0.9:8300":     "192.168.0.9:8300",
		"hy300.local:8300":     "hy300.local:8300",
		"127.0.0.1:8399":       "127.0.0.1:8399",
		"malicioso.example":    "192.168.0.9:8300",
		"10.6.6.6:8300":        "192.168.0.9:8300",
		"casa.duckdns.org:443": "192.168.0.9:8300", // sem DuckDNS configurado
	} {
		if got := s.qrHost(host, ips); got != want {
			t.Errorf("%s: %s, queria %s", host, got, want)
		}
	}
	s.TLS = true
	v := s.Config.Get()
	v.DuckDNS.Domain, v.DuckDNS.Token = "casa", "t"
	if err := s.Config.Set(v); err != nil {
		t.Fatal(err)
	}
	if got := s.qrHost("casa.duckdns.org:443", ips); got != "casa.duckdns.org:443" {
		t.Errorf("DuckDNS do proprio projetor: %s", got)
	}
}

func TestPareamentoMostraEnderecoDoProjetor(t *testing.T) {
	s, f, _ := newTest(t)
	req := httptest.NewRequest("POST", "http://malicioso.example/api/auth/pair/start", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("start: %d", rec.Code)
	}
	if h := strings.Join(f.History(), "\n"); strings.Contains(h, "malicioso") {
		t.Fatalf("o projetor mostrou o endereco de quem pediu: %s", h)
	}
}

func TestRootNaoCaiPelaRotaAntiga(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	root := s.Auth.Root()
	if err := s.Auth.AddUser("beto", "segredo2", auth.Admin, false); err != nil {
		t.Fatal(err)
	}
	if c := do(h, "DELETE", "/api/users/"+root, "").Code; c != 400 {
		t.Errorf("apagar o root: %d", c)
	}
	if c := do(h, "PATCH", "/api/users/"+root, `{"role":"user","qr":true}`).Code; c != 400 {
		t.Errorf("rebaixar o root: %d", c)
	}
	if s.Auth.Root() != root {
		t.Fatalf("root mudou para %s", s.Auth.Root())
	}
}

// Bloquear ou desconectar alguem corta tambem a fala e o compartilhamento em andamento.
func TestSessaoEncerradaCortaConexoesLongas(t *testing.T) {
	for _, path := range []string{"/api/talk/ws", "/api/share/ws"} {
		s, _, _ := newTest(t)
		s.WSTiming = hub.Timing{Ping: 20 * time.Millisecond, Timeout: 5 * time.Second}
		srv := httptest.NewServer(s.Handler())
		code, c, r := dialWS(t, srv, path, testTok)
		if code != 101 {
			t.Fatalf("%s: %d", path, code)
		}
		if _, err := s.Auth.RevokeUser("ana"); err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(3 * time.Second))
		for {
			if _, err := r.ReadByte(); err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					t.Errorf("%s: seguiu aberta depois de encerrar a sessao", path)
				}
				break
			}
		}
		srv.Close()
	}
}

func TestModoConvidadoNaoProjetaSala(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if err := s.Auth.AddUser("bia", "segredo2", auth.User, false); err != nil {
		t.Fatal(err)
	}
	room, err := s.Games.Create("bia")
	if err != nil {
		t.Fatal(err)
	}
	v := s.Config.Get()
	v.Server.Guest = true
	if err := s.Config.Set(v); err != nil {
		t.Fatal(err)
	}
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	req := httptest.NewRequest("POST", "/api/games/room/"+room.Code+"/project", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("projetar no modo convidado: %d", rec.Code)
	}
}
