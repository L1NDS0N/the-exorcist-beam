package api

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/webpush"
)

func testSub(t *testing.T, endpoint, user string) webpush.Subscription {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s := webpush.Subscription{Endpoint: endpoint, User: user}
	s.Keys.P256dh = base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes())
	s.Keys.Auth = base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	return s
}

func newPush(t *testing.T, hc *http.Client) *Push {
	t.Helper()
	v, err := webpush.LoadVAPID("")
	if err != nil {
		t.Fatal(err)
	}
	return &Push{VAPID: v, Subs: webpush.NewStore(""), HTTP: hc}
}

func TestPushTesteSoNosAparelhosDaConta(t *testing.T) {
	var ana, outros atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/ana") {
			ana.Add(1)
		} else {
			outros.Add(1)
		}
		w.WriteHeader(201)
	}))
	defer srv.Close()
	s, _, now := newTest(t)
	s.Push = newPush(t, nil)
	s.Push.out = srv.Client()
	for _, x := range [][2]string{{"/ana1", "ana"}, {"/ana2", "ana"}, {"/bia", "bia"}, {"/antiga", ""}} {
		s.Push.Subs.Add(testSub(t, srv.URL+x[0], x[1]))
	}
	h := s.Handler()
	if w := do(h, "POST", "/api/push/test", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"sent":2`) {
		t.Fatal(w.Code, w.Body)
	}
	if ana.Load() != 2 || outros.Load() != 0 {
		t.Fatalf("ana %d, outros %d", ana.Load(), outros.Load())
	}
	if w := do(h, "POST", "/api/push/test", ""); w.Code != http.StatusTooManyRequests || ana.Load() != 2 {
		t.Fatalf("repetido em seguida: %d", w.Code)
	}
	if !s.Push.allowTest("bia", *now) {
		t.Fatal("o intervalo vale por conta")
	}
	*now = now.Add(pushTestEvery)
	if w := do(h, "POST", "/api/push/test", ""); w.Code != 200 {
		t.Fatalf("depois do intervalo: %d", w.Code)
	}
}

func TestPushConfereODestinoNaConexao(t *testing.T) {
	var hit atomic.Bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	defer srv.Close()
	base := srv.Client()
	p := newPush(t, base)
	for url, want := range map[string]string{srv.URL: "porta", "https://127.0.0.1/x": "bloqueado", "https://localhost/x": "bloqueado"} {
		err := p.VAPID.Send(t.Context(), p.client(), testSub(t, url, "ana"), []byte("{}"), 60)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", url, err)
		}
	}
	if hit.Load() || p.client() == base || base.Transport == p.client().Transport {
		t.Fatal("o cliente das notificacoes deveria ser um clone com a propria conexao")
	}
}
