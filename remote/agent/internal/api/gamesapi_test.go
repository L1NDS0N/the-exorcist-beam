package api

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newRoom(t *testing.T, h http.Handler) string {
	t.Helper()
	var b struct{ Code string }
	rec := do(h, "POST", "/api/games/rooms", "")
	if json.Unmarshal(rec.Body.Bytes(), &b); rec.Code != 200 || len(b.Code) != 4 {
		t.Fatalf("criar: %d %s", rec.Code, rec.Body)
	}
	return b.Code
}

func TestJogosConvidadoEntraSoNaSala(t *testing.T) {
	s, _, _ := newTest(t)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	h := srv.Config.Handler
	for _, c := range [][2]string{{"GET", "/api/games"}, {"POST", "/api/games/rooms"}} {
		if code := anon(h, c[0], c[1], "").Code; code != 401 {
			t.Errorf("%s sem login: %d", c[1], code)
		}
	}
	room := "/api/games/room/" + strings.ToLower(newRoom(t, h))
	if rec := anon(h, "GET", room, ""); !strings.Contains(rec.Body.String(), `"known":false`) {
		t.Fatalf("info: %s", rec.Body)
	}
	if code, _, _ := dialWS(t, srv, room+"/ws", "nada"); code != 401 {
		t.Fatalf("WebSocket sem entrar: %d", code)
	}
	rec := anon(h, "POST", room+"/join", `{"nick":"Tio Zé"}`)
	ck := rec.Header().Get("Set-Cookie")
	if rec.Code != 204 || !strings.Contains(ck, "HttpOnly") || !strings.Contains(ck, "Path=/api/games/room/") {
		t.Fatalf("join: %d %q", rec.Code, ck)
	}
	// o cookie de convidado abre so a sala, nunca o painel
	guest := rec.Result().Cookies()[0]
	if code, _, _ := dialWS(t, srv, room+"/ws", "x; "+guest.Name+"="+guest.Value); code != 101 {
		t.Fatalf("convidado: %d", code)
	}
	req := httptest.NewRequest("GET", "/api/state", nil)
	req.AddCookie(guest)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: guest.Value})
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != 401 {
		t.Fatalf("convidado usou o painel: %d", out.Code)
	}
	if code, _, _ := dialWS(t, srv, room+"/ws?tv=1", ""); code != 101 {
		t.Fatalf("telao com o codigo: %d", code)
	}
}

func TestJogosQRECodigoErrado(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	code := newRoom(t, h)
	req := httptest.NewRequest("GET", "http://192.168.0.9:8300/api/games/room/"+code+"/qr", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var q struct {
		Link string
		Rows []string
	}
	json.Unmarshal(rec.Body.Bytes(), &q)
	if q.Link != "http://192.168.0.9:8300/sala/"+code || len(q.Rows) < 21 || len(q.Rows[0]) != len(q.Rows) {
		t.Fatalf("qr: %+v", q)
	}
	for range 5 {
		if c := anon(h, "GET", "/api/games/room/ZZZZ1", "").Code; c != 404 {
			t.Fatalf("codigo errado: %d", c)
		}
	}
	if c := anon(h, "GET", "/api/games/room/"+code, "").Code; c != 429 {
		t.Fatalf("deveria limitar tentativas: %d", c)
	}
	if c := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"segredo1"}`).Code; c != 428 { // senha conferida; falta o QR
		t.Fatalf("errar a sala nao pode travar o login: %d", c)
	}
}

func TestReachable(t *testing.T) {
	ips := []net.IP{net.IPv4(192, 168, 0, 9)}
	for in, want := range map[string]string{
		"127.0.0.1:8300": "192.168.0.9:8300", "localhost": "192.168.0.9", "[::1]:8300": "192.168.0.9:8300",
		"192.168.0.7:8300": "192.168.0.7:8300", "casa.duckdns.org": "casa.duckdns.org",
	} {
		if got := reachable(in, ips); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
	if got := reachable("127.0.0.1:8300", nil); got != "127.0.0.1:8300" {
		t.Errorf("sem rede: %s", got)
	}
}

func TestJogosProjetarSoAnfitriao(t *testing.T) {
	s, f, _ := newTest(t)
	h := s.Handler()
	room := "/api/games/room/" + newRoom(t, h)
	if code := anon(h, "POST", room+"/project", "").Code; code != 403 {
		t.Fatalf("convidado projetou: %d", code)
	}
	rec := do(h, "POST", room+"/project", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "/tv?sala=") {
		t.Fatalf("projetar: %d %s", rec.Code, rec.Body)
	}
	if h := strings.Join(f.History(), "\n"); !strings.Contains(h, "io.hy300.painel/.TelaoActivity") || !strings.Contains(h, "/tv?sala=") {
		t.Fatalf("nao abriu o telao: %s", h)
	}
}

// O anfitriao manda o baralho inteiro no "start"; o convidado nao pode mandar mensagem desse tamanho.
func TestAnfitriaoComecaComBaralhoGrande(t *testing.T) {
	s, _, _ := newTest(t)
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	h := srv.Config.Handler
	path := "/api/games/room/" + newRoom(t, h)
	var cards []map[string]any
	for i := range 600 {
		cards = append(cards, map[string]any{"word": fmt.Sprintf("palavra numero %d", i), "theme": "Enigmas", "d": 2, "emoji": "🌹👸🐻", "hint": "Filme"})
	}
	msg, _ := json.Marshal(map[string]any{"type": "start", "game": "quiz", "options": map[string]any{"questions": 5, "seconds": 15, "cards": cards}})
	if len(msg) < 40<<10 {
		t.Fatalf("mensagem pequena demais para o teste: %d", len(msg))
	}
	rec := anon(h, "POST", path+"/join", `{"nick":"Bia"}`)
	guest := rec.Result().Cookies()[0]
	_, gc, gr := dialWS(t, srv, path+"/ws", "x; "+guest.Name+"="+guest.Value)
	_, c, r := dialWS(t, srv, path+"/ws", testTok)
	c.Write(maskedText(msg))
	if !waitText(r, `"phase":"ready"`) {
		t.Fatal("a partida nao comecou")
	}
	gc.Write(maskedText(msg))
	if waitText(gr, "nunca chega") {
		t.Fatal("impossivel")
	}
	if _, err := gr.ReadByte(); err == nil {
		t.Fatal("convidado mandou mensagem gigante e continuou ligado")
	}
}

// maskedText monta um quadro de texto do navegador (mascara zero).
func maskedText(p []byte) []byte {
	f := binary.BigEndian.AppendUint64([]byte{0x81, 0x80 | 127}, uint64(len(p)))
	return append(append(f, 0, 0, 0, 0), p...)
}

// waitText le ate achar want; falso se a conexao cair ou o prazo do teste vencer.
func waitText(r *bufio.Reader, want string) bool {
	var got []byte
	for {
		b, err := r.ReadByte()
		if err != nil {
			return false
		}
		if got = append(got, b); b == want[len(want)-1] && bytes.HasSuffix(got, []byte(want)) {
			return true
		}
	}
}
