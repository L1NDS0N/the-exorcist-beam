package hub

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// dial abre um WebSocket cru contra um servidor que ecoa o texto recebido.
func dial(t *testing.T, tm Timing, alive func() bool) (net.Conn, *bufio.Reader) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, err := Upgrade(w, r)
		if err != nil {
			return
		}
		p := NewPeer()
		Run(s, p, tm, alive, func(b []byte) { p.Send(b) })
	}))
	t.Cleanup(srv.Close)
	c, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: x\r\nConnection: keep-alive, Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
	r := bufio.NewReader(c)
	res, err := http.ReadResponse(r, nil)
	if err != nil || res.StatusCode != 101 || res.Header.Get("Sec-WebSocket-Accept") != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" { // exemplo da RFC 6455
		t.Fatalf("handshake: %v %+v", err, res)
	}
	return c, r
}

func frame(b0 byte, p []byte) []byte {
	f := []byte{b0}
	if len(p) < 126 {
		f = append(f, 0x80|byte(len(p)))
	} else {
		f = binary.BigEndian.AppendUint16(append(f, 0x80|126), uint16(len(p)))
	}
	mask := []byte{1, 2, 3, 4}
	f = append(f, mask...)
	for i, x := range p {
		f = append(f, x^mask[i%4])
	}
	return f
}

// next le um quadro do servidor (sem mascara).
func next(t *testing.T, r *bufio.Reader) (byte, string) {
	t.Helper()
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		t.Fatalf("sem resposta: %v", err)
	}
	n := int(h[1])
	if n == 126 {
		var b [2]byte
		io.ReadFull(r, b[:])
		n = int(binary.BigEndian.Uint16(b[:]))
	}
	p := make([]byte, n)
	io.ReadFull(r, p)
	return h[0] & 0x0F, string(p)
}

func TestEcoFragmentoEPing(t *testing.T) {
	c, r := dial(t, Timing{}, nil)
	long := strings.Repeat("é", 200)
	c.Write(frame(0x81, []byte(long)))
	if op, s := next(t, r); op != opText || s != long {
		t.Fatalf("eco: %d %q", op, s)
	}
	c.Write(frame(0x01, []byte("a \xc3")))  // corta no meio de um caractere
	c.Write(frame(0x89, []byte("ping")))    // controle no meio dos fragmentos
	c.Write(frame(0x80, []byte("\xa9 ok"))) // fim
	if op, s := next(t, r); op != opPong || s != "ping" {
		t.Fatalf("pong: %d %q", op, s)
	}
	if op, s := next(t, r); op != opText || s != "a é ok" {
		t.Fatalf("fragmentos: %d %q", op, s)
	}
}

func TestFechaQuadroInvalido(t *testing.T) {
	big := binary.BigEndian.AppendUint64([]byte{0x81, 0x80 | 127}, 1<<40) // nao pode alocar isso
	for name, tc := range map[string]struct {
		send []byte
		code uint16
	}{
		"sem mascara":  {[]byte{0x81, 0x01, 'a'}, closeProtocol},
		"grande":       {frame(0x81, make([]byte, MaxFrame+1)), closeTooBig},
		"gigante":      {big, closeTooBig},
		"binario":      {frame(0x82, []byte("x")), closeUnsupported},
		"utf-8 ruim":   {frame(0x81, []byte("\xff")), closeBadData},
		"continuacao":  {frame(0x80, []byte("x")), closeProtocol},
		"fim normal":   {frame(0x88, nil), closeNormal},
		"ping gigante": {frame(0x89, make([]byte, 126)), closeProtocol},
	} {
		c, r := dial(t, Timing{}, nil)
		c.Write(tc.send)
		op, p := next(t, r)
		if op != opClose || binary.BigEndian.Uint16([]byte(p)) != tc.code {
			t.Errorf("%s: op %d %q", name, op, p)
		}
	}
}

func TestSemSinalDeVidaCai(t *testing.T) {
	c, r := dial(t, Timing{Ping: 20 * time.Millisecond, Timeout: 150 * time.Millisecond}, nil)
	for range 12 { // respondendo aos pings a conexao vive alem do prazo
		if op, _ := next(t, r); op != opPing {
			t.Fatal("esperava ping")
		}
		c.Write(frame(0x8A, nil))
	}
	if _, err := io.Copy(io.Discard, r); err != nil && !strings.Contains(err.Error(), "reset") { // parou de responder: servidor fecha
		t.Fatalf("deveria ter fechado: %v", err)
	}
}

func TestSessaoEncerradaDerruba(t *testing.T) {
	_, r := dial(t, Timing{Ping: 10 * time.Millisecond}, func() bool { return false })
	if b, err := io.ReadAll(r); err != nil || len(b) != 0 {
		t.Fatalf("got %q %v", b, err)
	}
}

func TestUpgradeRecusa(t *testing.T) {
	ok := map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="}
	for name, tc := range map[string]struct {
		k, v string
		code int
	}{
		"http comum":   {"Upgrade", "", 426},
		"versao":       {"Sec-WebSocket-Version", "8", 426},
		"chave":        {"Sec-WebSocket-Key", "curta", 426},
		"outra origem": {"Origin", "https://malicioso.example", 403},
	} {
		req := httptest.NewRequest("GET", "/api/ws", nil)
		for k, v := range ok {
			req.Header.Set(k, v)
		}
		req.Header.Set(tc.k, tc.v)
		rec := httptest.NewRecorder()
		if _, err := Upgrade(rec, req); err == nil || rec.Code != tc.code {
			t.Errorf("%s: %d %v", name, rec.Code, err)
		}
	}
}
