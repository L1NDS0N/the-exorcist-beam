package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHitsLimitaOTotalESeguraOsBloqueados(t *testing.T) {
	l := limiter{fails: hits{}}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for range failLimit {
		l.attempt("bloqueado", now)
	}
	for i := range maxHits * 2 {
		now = now.Add(time.Millisecond)
		if !l.attempt(fmt.Sprint("ip", i), now) {
			t.Fatal("chave nova deveria caber no lugar da mais antiga")
		}
	}
	if len(l.fails) > maxHits {
		t.Fatalf("%d chaves", len(l.fails))
	}
	if !l.blocked("bloqueado", now) {
		t.Fatal("bloqueio ativo foi apagado")
	}
	if len(l.fails[fmt.Sprint("ip", maxHits*2-1)]) != 1 {
		t.Fatal("a mais nova deveria estar guardada")
	}
	if l.blocked("outro", now.Add(failWindow)) || len(l.fails) != 0 {
		t.Fatalf("vencidas deveriam sair: %d", len(l.fails))
	}
}

func TestHitsCheioDeBloqueadosNaoAceitaChaveNova(t *testing.T) {
	l := limiter{fails: hits{}}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range maxHits {
		for range failLimit {
			l.fail(fmt.Sprint(i), now)
		}
	}
	l.fail("novo", now)
	if l.attempt("novo", now) || len(l.fails) != maxHits || !l.blocked("0", now) {
		t.Fatal("cheio de bloqueados: nada sai e nada entra")
	}
	if !l.attempt("novo", now.Add(failWindow)) {
		t.Fatal("depois de vencer deveria caber")
	}
}

func TestSenhaCertaNaoDeixaChaveGuardada(t *testing.T) {
	l := limiter{fails: hits{}}
	now := time.Now()
	l.attempt("ip", now)
	l.ok("ip", now)
	if len(l.fails) != 0 {
		t.Fatal(l.fails)
	}
}

func TestAutocadastroLimitaOTotalDeIPs(t *testing.T) {
	var g signups
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for range signupPerMin {
		g.allowIP("cheio", now)
	}
	for i := range maxHits + 50 {
		g.allowIP(fmt.Sprint(i), now)
	}
	if len(g.byIP) > maxHits || g.allowIP("cheio", now) {
		t.Fatalf("%d IPs; o que atingiu o limite deveria continuar nele", len(g.byIP))
	}
	if !g.allowIP("cheio", now.Add(time.Minute)) || len(g.byIP) != 1 {
		t.Fatalf("vencidos deveriam sair: %d", len(g.byIP))
	}
}

func TestRepasseVagasPorPessoaENoTotal(t *testing.T) {
	gate, in := make(chan struct{}), make(chan struct{}, 10)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		in <- struct{}{}
		<-gate
	}))
	defer srv.Close()
	lim, c := &relayLimiter{}, srvClient(srv)
	req := relayReq{Base: "https://provedor.test/v1", Path: "/models", Method: "GET"}
	done := make(chan int, relayTotal)
	for i := range relayTotal {
		go func() { done <- relayCall(t, c, lim, req, fmt.Sprint("p", i)).Code }()
	}
	for range relayTotal {
		<-in
	}
	if w := relayCall(t, c, lim, req, "p0"); w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), "você já tem") {
		t.Errorf("segundo da mesma pessoa: %d %s", w.Code, w.Body)
	}
	if w := relayCall(t, c, lim, req, "outra"); w.Code != http.StatusTooManyRequests || !strings.Contains(w.Body.String(), "outros pedidos") {
		t.Errorf("projetor cheio: %d %s", w.Code, w.Body)
	}
	close(gate)
	for range relayTotal {
		if code := <-done; code != 200 {
			t.Errorf("em curso: %d", code)
		}
	}
	if w := relayCall(t, c, lim, req, "p0"); w.Code != 200 || lim.total != 0 || len(lim.busy) != 0 {
		t.Fatalf("as vagas deveriam voltar: %d, %d em uso", w.Code, lim.total)
	}
}
