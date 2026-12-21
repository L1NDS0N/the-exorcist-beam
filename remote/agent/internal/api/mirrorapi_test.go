package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/mirror"
)

func TestTapEscalaParaATela(t *testing.T) {
	s, f, _ := newTest(t)
	s.ScreenW, s.ScreenH = 1024, 600
	if c := do(s.Handler(), "POST", "/api/input/tap", `{"x":0.5,"y":1.7}`).Code; c != 204 {
		t.Fatal(c)
	}
	do(s.Handler(), "POST", "/api/input/tap", `{"x":0,"y":0,"x2":1,"y2":0,"swipe":true,"ms":1}`)
	h := strings.Join(f.History(), "|")
	if !strings.Contains(h, "input tap 512 599") || !strings.Contains(h, "input swipe 0 0 1023 0 50") {
		t.Fatalf("chamadas: %s", h)
	}
}

func TestEspelhoTransmiteEExigeLogin(t *testing.T) {
	s, _, _ := newTest(t)
	s.Mirror = mirror.New(func(ctx context.Context, _ ...string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("\x00\x00\x00\x01\x67abc")), nil
	})
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	if r, _ := http.Get(srv.URL + "/api/mirror"); r.StatusCode != 401 {
		t.Fatalf("sem login: %d", r.StatusCode)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/mirror?q=baixa", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: testTok})
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 5)
	if _, err := io.ReadFull(r.Body, buf); err != nil || string(buf) != "\x00\x00\x00\x01\x67" {
		t.Fatalf("fluxo: %q %v", buf, err)
	}
}
