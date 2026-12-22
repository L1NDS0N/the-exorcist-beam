package api

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// blockingLog entrega uma linha e fica aberto, como o logcat de verdade, ate ser fechado.
func blockingLog(closed chan<- struct{}) func(context.Context, ...string) (io.ReadCloser, error) {
	return func(context.Context, ...string) (io.ReadCloser, error) {
		pr, pw := io.Pipe()
		go io.WriteString(pw, "12-22 10:07:39.123  9012  9012 W Player: travou\n")
		return closer{pr, closed}, nil
	}
}

type closer struct {
	*io.PipeReader
	closed chan<- struct{}
}

func (c closer) Close() error { c.closed <- struct{}{}; return c.PipeReader.Close() }

func TestLogsSoAdminEParaAoSair(t *testing.T) {
	s, _, _ := newTest(t)
	s.WSTiming = hub.Timing{Ping: 10 * time.Millisecond}
	closed := make(chan struct{}, 9)
	s.Logcat = blockingLog(closed)
	s.Auth.AddUser("bia", "segredo2", auth.User, false)
	bia, _ := s.Auth.Login("bia", "segredo2", "")
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()

	if code, _, _ := dialWS(t, srv, "/api/admin/logs?level=I", bia); code != 403 {
		t.Fatalf("usuario comum: %d", code)
	}
	if code, _, _ := dialWS(t, srv, "/api/admin/logs?level=I;reboot", testTok); code != 400 {
		t.Fatalf("nivel invalido: %d", code)
	}
	code, conn, r := dialWS(t, srv, "/api/admin/logs?level=I", testTok)
	if code != 101 {
		t.Fatalf("admin: %d", code)
	}
	got := ""
	for b := make([]byte, 256); !strings.Contains(got, `"msg":"travou"`); {
		n, err := r.Read(b)
		if err != nil {
			t.Fatalf("esperava a linha, veio %q (%v)", got, err)
		}
		got += string(b[:n])
	}
	conn.Close()
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("logcat continuou rodando sem ninguem olhando")
	}
}

func TestLogsLimitaTelas(t *testing.T) {
	s, _, _ := newTest(t)
	s.Logcat = blockingLog(make(chan struct{}, 9))
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	for i := range maxLogViewers + 1 {
		want := 101
		if i == maxLogViewers {
			want = 429
		}
		if code, _, _ := dialWS(t, srv, "/api/admin/logs?level=I", testTok); code != want {
			t.Fatalf("tela %d: %d", i+1, code)
		}
	}
}
