package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
)

func TestAdminLocal(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	st, _ := auth.New("", func() time.Time { return now })
	st.AddUser("ana", "segredo1", auth.Admin, true)
	now = now.Add(time.Minute)
	st.AddUser("bia", "segredo2", auth.User, false)
	tok, _ := st.Login("bia", "segredo2", "Firefox")
	s := &Server{Auth: st, Version: "v1.2.3", Addr: ":8300", Now: func() time.Time { return now }, Started: now.Add(-time.Hour)}
	exited := make(chan bool, 1)
	s.Exit = func() { exited <- true }
	h := s.LocalHandler(nil)
	do := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		return w
	}

	var stt AdminStatus
	json.Unmarshal(do("GET", "/admin/status", "").Body.Bytes(), &stt)
	if stt.Root != "ana" || stt.Users != 2 || stt.Sessions != 1 || stt.UptimeSec != 3600 || stt.Port != "8300" {
		t.Fatalf("status: %+v", stt)
	}
	if w := do("POST", "/admin/users/ana/block", `{"blocked":true}`); w.Code != 400 {
		t.Fatalf("root bloqueado: %d", w.Code)
	}
	if w := do("POST", "/admin/users/bia/block", `{"blocked":true}`); w.Code != 204 {
		t.Fatalf("bloquear: %d", w.Code)
	}
	if _, ok := st.Check(tok); ok {
		t.Fatal("bloqueio deveria derrubar a sessao")
	}
	if _, err := st.Login("bia", "segredo2", ""); err != auth.ErrBlocked {
		t.Fatalf("login bloqueado: %v", err)
	}
	do("POST", "/admin/users/bia/block", `{"blocked":false}`)
	tok, _ = st.Login("bia", "segredo2", "Chrome")
	if w := do("POST", "/admin/users/bia/disconnect", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"revoked":1`) {
		t.Fatalf("desconectar: %d %s", w.Code, w.Body)
	}
	var hist []auth.Access
	json.Unmarshal(do("GET", "/admin/history", "").Body.Bytes(), &hist)
	if len(hist) != 2 || hist[0].Agent != "Chrome" || hist[0].Method != "senha" {
		t.Fatalf("historico: %+v", hist)
	}
	st.Login("bia", "segredo2", "x")
	var ses []auth.SessionInfo
	json.Unmarshal(do("GET", "/admin/sessions", "").Body.Bytes(), &ses)
	if len(ses) != 1 || do("DELETE", "/admin/sessions/"+ses[0].ID, "").Code != 204 || len(st.Sessions()) != 0 {
		t.Fatalf("encerrar sessao: %+v", ses)
	}
	var reg map[string]string
	json.Unmarshal(do("POST", "/admin/root/regenerate", "").Body.Bytes(), &reg)
	if reg["name"] != "ana" || len(reg["password"]) != 12 || reg["qr"] == "" {
		t.Fatalf("regerar: %v", reg)
	}
	if _, err := st.Login("ana", reg["password"], ""); err != nil {
		t.Fatal("senha nova do root nao funciona")
	}
	if w := do("POST", "/admin/root/password", `{"password":"123"}`); w.Code != 400 {
		t.Fatalf("senha fraca: %d", w.Code)
	}
	do("POST", "/admin/root/password", `{"password":"novasenha"}`)
	if !st.Verify("ana", "novasenha") {
		t.Fatal("troca de senha do root")
	}
	st.Login("bia", "segredo2", "")
	if w := do("POST", "/admin/sessions/revoke-all", ""); !strings.Contains(w.Body.String(), `"revoked":1`) {
		t.Fatalf("encerrar todas: %s", w.Body)
	}
	if w := do("POST", "/admin/server/stop", ""); w.Code != http.StatusAccepted {
		t.Fatalf("stop: %d", w.Code)
	}
	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("agente nao desligou")
	}

	s.LocalPeer = func(*http.Request) bool { return false }
	if w := do("GET", "/admin/users", ""); w.Code != 403 {
		t.Fatalf("outro app: %d", w.Code)
	}
}

func TestPeerUID(t *testing.T) {
	tab := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:206D 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1
   1: 0100007F:B4C2 0100007F:206D 01 00000000:00000000 00:00000000 00000000 10057        0 2
`
	at := netip.MustParseAddrPort
	if uid, ok := PeerUID(tab, at("127.0.0.1:46274"), 8301); !ok || uid != 10057 {
		t.Fatalf("uid: %d %v", uid, ok)
	}
	if _, ok := PeerUID(tab, at("127.0.0.1:1234"), 8301); ok {
		t.Fatal("porta inexistente")
	}
	// outro app repete a porta em 127.0.0.2 e deixa a conexao fechando (TIME_WAIT mostra uid 0)
	forged := strings.Replace(tab, "   1: ", "   1: 0200007F:B4C2 0100007F:206D 06 0:0 0:0 0 0 0 3\n   2: ", 1)
	if uid, _ := PeerUID(forged, at("127.0.0.1:46274"), 8301); uid != 10057 {
		t.Fatalf("aceitou o uid de outro endereco: %d", uid)
	}
	if _, ok := PeerUID(forged, at("127.0.0.2:46274"), 8301); ok {
		t.Fatal("conexao fechando nao identifica ninguem")
	}
	six := "  0: 0000000000000000FFFF00000100007F:B4C2 0000000000000000FFFF00000100007F:206D 01 0:0 0:0 0 10057 0 2\n"
	if uid, ok := PeerUID(six, at("127.0.0.1:46274"), 8301); !ok || uid != 10057 {
		t.Fatalf("tcp6: %d %v", uid, ok)
	}
}
