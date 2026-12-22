package api

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// dialWS abre um WebSocket com o cookie dado e devolve o status e o leitor.
func dialWS(t *testing.T, srv *httptest.Server, path, cookie string) (int, net.Conn, *bufio.Reader) {
	t.Helper()
	c, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "GET "+path+" HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nCookie: "+cookieName+"="+cookie+"\r\n\r\n")
	r := bufio.NewReader(c)
	res, err := http.ReadResponse(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, c, r
}

func TestWSExigeSessaoECaiNoLogout(t *testing.T) {
	s, _, _ := newTest(t)
	s.WSTiming = hub.Timing{Ping: 10 * time.Millisecond}
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	if code, _, _ := dialWS(t, srv, "/api/ws", "invalido"); code != 401 {
		t.Fatalf("sem sessao: %d", code)
	}
	code, _, r := dialWS(t, srv, "/api/ws", testTok)
	if code != 101 {
		t.Fatalf("com sessao: %d", code)
	}
	b := make([]byte, 140) // historico + presenca
	if _, err := io.ReadFull(r, b); err != nil || !strings.Contains(string(b), `"name":"ana"`) {
		t.Fatalf("presenca: %q %v", b, err)
	}
	if l := s.Hub.List(); len(l) != 1 || l[0].Device != "pc" {
		t.Fatalf("lista: %+v", l)
	}
	s.Auth.Logout(testTok)
	if _, err := io.Copy(io.Discard, r); err != nil && !strings.Contains(err.Error(), "reset") {
		t.Fatalf("logout deveria derrubar: %v", err)
	}
	for i := 0; len(s.Hub.List()) != 0; i++ {
		if i > 100 {
			t.Fatal("continuou online depois do logout")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
