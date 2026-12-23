package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"log"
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

func TestRelayTarget(t *testing.T) {
	bad := [][2]string{
		{"http://api.x.com/v1", "/models"},
		{"https://api.x.com/v1", "/../admin"},
		{"https://api.x.com/v1", "models"},
		{"https://api.x.com/v1", "/models?x=1"},
		{"https://u:p@api.x.com/v1", "/models"},
		{"ftp://api.x.com", "/models"},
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
}

func TestRelayIPAllowed(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.5", "172.16.0.1", "169.254.169.254", "::1", "fe80::1", "100.64.0.1", "0.0.0.0", "::ffff:127.0.0.1", "fc00::1"} {
		if relayIPAllowed(netip.MustParseAddr(s)) {
			t.Errorf("%s deveria ser bloqueado", s)
		}
	}
	if !relayIPAllowed(netip.MustParseAddr("8.8.8.8")) {
		t.Error("IP público deveria passar")
	}
}

func TestRelayBlocksLoopbackAfterDNS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { t.Error("não devia chegar") }))
	defer srv.Close()
	w := relayCall(t, testClient(relayIPAllowed), &relayLimiter{}, relayReq{Base: srv.URL + "/v1", Path: "/models", Method: "GET"}, "ana")
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status %d", w.Code)
	}
	// "localhost" resolve para loopback: também barrado
	w = relayCall(t, testClient(relayIPAllowed), &relayLimiter{}, relayReq{Base: strings.Replace(srv.URL, "127.0.0.1", "localhost", 1) + "/v1", Path: "/models", Method: "GET"}, "ana")
	if w.Code != http.StatusBadGateway {
		t.Fatalf("localhost status %d", w.Code)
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
	all := func(netip.Addr) bool { return true }
	w := relayCall(t, testClient(all), &relayLimiter{}, relayReq{Base: srv.URL + "/v1", Path: "/chat/completions", Key: "sk-SEGREDO", Body: `{"model":"x","stream":true,"messages":[{"role":"user","content":"CORPO-SECRETO"}]}`}, "ana")
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/event-stream" || !strings.Contains(w.Body.String(), "[DONE]") {
		t.Fatalf("%d %q %q", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	if !w.Flushed {
		t.Error("streaming sem flush")
	}
	if strings.Contains(logs.String(), "SEGREDO") || strings.Contains(logs.String(), "CORPO-SECRETO") {
		t.Fatalf("log vazou: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "ai-relay 127.0.0.1") {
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
