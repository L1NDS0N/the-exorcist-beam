package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

func relayCall(t *testing.T, client *http.Client, lim *relayLimiter, b relayReq, user string) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(b)
	r := httptest.NewRequest("POST", "/api/ai/relay", bytes.NewReader(raw))
	r.Header.Set("Cookie", "sessao=abc")
	if user != "" {
		r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, auth.UserInfo{Name: user}))
	}
	w := httptest.NewRecorder()
	(&Server{}).aiRelayWith(w, r, client, lim)
	return w
}

func testClient(allow func(netip.Addr) bool) *http.Client {
	c := newRelayClient(allow)
	c.Transport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	return c
}

// srvClient conecta sempre no servidor de teste, qualquer que seja o host do pedido.
func srvClient(srv *httptest.Server) *http.Client {
	c := testClient(nil)
	c.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
	}
	return c
}

func TestRelayTarget(t *testing.T) {
	bad := [][2]string{
		{"http://api.x.com/v1", "/models"},
		{"https://api.x.com/v1", "/../admin"},
		{"https://api.x.com/v1", "models"},
		{"https://api.x.com/v1", "/models?x=1"},
		{"https://u:p@api.x.com/v1", "/models"},
		{"ftp://api.x.com", "/models"},
		{"https://api.x.com:8443/v1", "/models"},
		{"https://api.x.com:80/v1", "/models"},
	}
	for _, c := range bad {
		if _, err := relayTarget(c[0], c[1]); err == nil {
			t.Errorf("deveria recusar %v", c)
		}
	}
	u, err := relayTarget("https://www.freeai.com/api/v1/", "/chat/completions")
	if err != nil || u.String() != "https://www.freeai.com/api/v1/chat/completions" {
		t.Fatalf("%v %v", u, err)
	}
	if _, err := relayTarget("https://api.x.com:443/v1", "/models"); err != nil {
		t.Fatalf("443 escrita na URL: %v", err)
	}
}

func TestRelayIPAllowed(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.5", "172.16.0.1", "169.254.169.254", "::1", "fe80::1", "100.64.0.1", "0.0.0.0", "::ffff:127.0.0.1", "fc00::1",
		"64:ff9b::a00:1", "64:ff9b:1::a00:1", "2001::1", "2002:a00:1::1", "2606:4700::1111%eth0"} {
		if relayIPAllowed(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria ser bloqueado", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "2606:4700:4700::1111", "2001:4860:4860::8888"} {
		if !relayIPAllowed(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria passar", s)
		}
	}
}

func TestRelayBlocksLoopbackAfterDNS(t *testing.T) {
	w := relayCall(t, testClient(relayIPAllowed), &relayLimiter{}, relayReq{Base: "https://127.0.0.1/v1", Path: "/models", Method: "GET"}, "ana")
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status %d", w.Code)
	}
	// "localhost" resolve para loopback: também barrado
	w = relayCall(t, testClient(relayIPAllowed), &relayLimiter{}, relayReq{Base: "https://localhost/v1", Path: "/models", Method: "GET"}, "ana")
	if w.Code != http.StatusBadGateway {
		t.Fatalf("localhost status %d", w.Code)
	}
	if _, err := relayDialer(relayIPAllowed)(context.Background(), "tcp", "127.0.0.1:443"); err == nil || !strings.Contains(err.Error(), "bloqueado") {
		t.Fatalf("a recusa deveria vir da conferência do IP: %v", err)
	}
	all := func(netip.Addr) bool { return true }
	if _, err := relayDialer(all)(context.Background(), "tcp", "127.0.0.1:8443"); err == nil || !strings.Contains(err.Error(), "porta") {
		t.Fatalf("só a porta 443 deveria passar: %v", err)
	}
}

func TestRelayHeadersStreamingAndNoKeyInLogs(t *testing.T) {
	var logs bytes.Buffer
	orig := log.Writer()
	defer log.SetOutput(orig)
	log.SetOutput(&logs)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			t.Error("cookie vazou")
		}
		if r.Header.Get("Authorization") != "Bearer sk-SEGREDO" {
			t.Errorf("auth %q", r.Header.Get("Authorization"))
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, s := range []string{"data: {\"a\":1}\n\n", "data: [DONE]\n\n"} {
			w.Write([]byte(s))
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()
	w := relayCall(t, srvClient(srv), &relayLimiter{}, relayReq{Base: "https://provedor.test/v1", Path: "/chat/completions", Key: "sk-SEGREDO", Body: `{"model":"x","stream":true,"messages":[{"role":"user","content":"CORPO-SECRETO"}]}`}, "ana")
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" || !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatalf("%d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	if !w.Flushed {
		t.Error("streaming sem flush")
	}
	if strings.Contains(logs.String(), "SEGREDO") || strings.Contains(logs.String(), "CORPO-SECRETO") {
		t.Fatalf("log vazou: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "ai-relay provedor.test") {
		t.Fatalf("log sem host/status: %s", logs.String())
	}
}

func TestRelayAuthAndRateLimit(t *testing.T) {
	if w := relayCall(t, nil, &relayLimiter{}, relayReq{}, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem login: %d", w.Code)
	}
	lim := &relayLimiter{}
	var last int
	for i := 0; i <= relayPerMinute; i++ {
		last = relayCall(t, nil, lim, relayReq{Base: "http://x", Path: "/m"}, "bob").Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("limite: %d", last)
	}
}
