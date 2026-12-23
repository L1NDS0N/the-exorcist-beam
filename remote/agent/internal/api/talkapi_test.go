package api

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

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

// wsSend manda uma mensagem do "navegador" (mascarada, como exige o RFC 6455).
func wsSend(t *testing.T, c net.Conn, op byte, p []byte) {
	t.Helper()
	h := []byte{0x80 | op}
	if len(p) < 126 {
		h = append(h, 0x80|byte(len(p)))
	} else {
		h = append(h, 0x80|126, byte(len(p)>>8), byte(len(p)))
	}
	mask := []byte{1, 2, 3, 4}
	h = append(h, mask...)
	b := make([]byte, len(p))
	for i := range p {
		b[i] = p[i] ^ mask[i%4]
	}
	if _, err := c.Write(append(h, b...)); err != nil {
		t.Fatal(err)
	}
}

// wsRecv le uma mensagem de texto do servidor (sem mascara, < 126 bytes).
func wsRecv(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, h[1]&0x7F)
	if _, err := io.ReadFull(r, b); err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func opus(seq uint16) []byte {
	b := []byte{talkOpus, 0, 0, 0, 0, 0, 0, 0xFC, 0xAA}
	binary.BigEndian.PutUint16(b[1:], seq)
	return b
}

// readTalk le um quadro do fluxo local ([tamanho u16][quadro]).
func readTalk(t *testing.T, r io.Reader) []byte {
	t.Helper()
	var n [2]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, binary.BigEndian.Uint16(n[:]))
	if _, err := io.ReadFull(r, b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTalkPermissaoUmLocutorERepasse(t *testing.T) {
	s, f, _ := newTest(t)
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	bia, _ := s.Auth.Login("bia", "segredo2", "")
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	local := httptest.NewServer(s.LocalHandler(nil))
	defer local.Close()

	// sem ninguem com o painel de fala: o app do projetor fecha
	if res, err := http.Get(local.URL + "/talk/stream"); err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("stream sem locutor: %v %v", res, err)
	}
	// usuario comum: so com a configuracao ligada
	if code, _, _ := dialWS(t, srv, "/api/talk/ws", bia); code != http.StatusForbidden {
		t.Fatalf("usuario comum sem permissao: %d", code)
	}
	code, ana, ar := dialWS(t, srv, "/api/talk/ws", testTok)
	if code != 101 {
		t.Fatalf("admin: %d", code)
	}
	for i := 0; !strings.Contains(strings.Join(f.History(), "\n"), TalkService); i++ {
		if i > 100 {
			t.Fatalf("nao abriu o TalkService: %v", f.History())
		}
		time.Sleep(10 * time.Millisecond)
	}
	v := s.Config.Get()
	v.Talk.Users = true
	s.Config.Set(v)
	code, bc, br := dialWS(t, srv, "/api/talk/ws", bia)
	if code != 101 {
		t.Fatalf("usuario comum liberado: %d", code)
	}

	res, err := http.Get(local.URL + "/talk/stream")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("stream: %v %v", res, err)
	}
	defer res.Body.Close()

	wsSend(t, ana, 0x1, []byte(`{"t":"start"}`))
	if m := wsRecv(t, ar); !strings.Contains(m, `"floor"`) {
		t.Fatalf("ana deveria ganhar a palavra: %s", m)
	}
	if b := readTalk(t, res.Body); b[0] != talkStart || string(b[7:]) != "ana" {
		t.Fatalf("inicio: %v", b)
	}
	wsSend(t, bc, 0x1, []byte(`{"t":"start"}`))
	if m := wsRecv(t, br); !strings.Contains(m, `"busy"`) || !strings.Contains(m, "ana") {
		t.Fatalf("bia deveria ver ana falando: %s", m)
	}
	wsSend(t, bc, 0x2, opus(9)) // quem nao tem a palavra e ignorado
	wsSend(t, ana, 0x2, opus(1))
	if b := readTalk(t, res.Body); b[0] != talkOpus || binary.BigEndian.Uint16(b[1:]) != 1 {
		t.Fatalf("quadro de audio: %v", b)
	}
	wsSend(t, ana, 0x1, []byte(`{"t":"stop"}`))
	if b := readTalk(t, res.Body); b[0] != talkStop {
		t.Fatalf("fim: %v", b)
	}
	wsSend(t, bc, 0x1, []byte(`{"t":"start"}`))
	if m := wsRecv(t, br); !strings.Contains(m, `"floor"`) {
		t.Fatalf("bia deveria ganhar a palavra depois: %s", m)
	}
	if b := readTalk(t, res.Body); b[0] != talkStart || string(b[7:]) != "bia" {
		t.Fatalf("inicio bia: %v", b)
	}
	// todos saem: o fluxo local termina (o app do projetor fecha)
	ana.Close()
	bc.Close()
	if b := readTalk(t, res.Body); b[0] != talkStop {
		t.Fatalf("fim ao sair: %v", b)
	}
	if _, err := io.ReadAll(res.Body); err != nil {
		t.Fatalf("fluxo deveria terminar: %v", err)
	}
}

// O painel so mostra "Falar no projetor" a quem pode: /api/auth/me diz sim ou nao, sem abrir a configuracao.
func TestMeDizQuemPodeFalar(t *testing.T) {
	s, _, _ := newTest(t)
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	bia, _ := s.Auth.Login("bia", "segredo2", "")
	check := func(tok, want string) {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("esperava %s em %s", want, rec.Body)
		}
	}
	check(testTok, `"talk":true`)
	check(bia, `"talk":false`)
	v := s.Config.Get()
	v.Talk.Users = true
	s.Config.Set(v)
	check(bia, `"talk":true`)
}
