package api

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/logbuf"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
)

const loginAna = `{"name":"ana","password":"segredo1"}`

// askLogin pede para entrar com senha e devolve o ID do pedido.
// anaQR: login da ana com o QR/codigo da tela junto (aparelho novo precisa dos dois fatores).
func anaQR(s *Server) string {
	return `{"name":"ana","password":"segredo1","secret":"` + s.Auth.StartPairing().Secret + `"}`
}

// askLogin: aparelho lembrado (ja passou pelo QR), entao a senha cai na aprovacao do projetor.
func askLogin(t *testing.T, s *Server, h http.Handler) string {
	t.Helper()
	dt, err := s.Auth.RememberDevice("", "ana", "teste")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(loginAna))
	req.AddCookie(&http.Cookie{Name: s.deviceName(), Value: dt})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var b struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &b)
	if rec.Code != http.StatusAccepted || b.ID == "" || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("login deveria esperar o projetor: %d %s", rec.Code, rec.Body)
	}
	return b.ID
}

// loginResult pergunta ate sair de "approval" (ou desiste em 300 ms, se for para continuar pendente).
func loginResult(h http.Handler, id string) (string, []*http.Cookie) {
	var b struct{ Status string }
	for i := 0; i < 30; i++ {
		rec := anon(h, "GET", "/api/auth/login/"+id, "")
		if rec.Code != 200 {
			return strconv.Itoa(rec.Code), nil
		}
		json.Unmarshal(rec.Body.Bytes(), &b)
		if b.Status != gApproval {
			return b.Status, rec.Result().Cookies()
		}
		time.Sleep(10 * time.Millisecond)
	}
	return b.Status, nil
}

func TestLoginEsperaOProjetor(t *testing.T) {
	s, _, _ := newTest(t)
	asked := make(chan guard.Alert, 20)
	answer := func(button int, err error) { // vale para os proximos avisos
		s.Ask = func(_ context.Context, a guard.Alert, _ []byte) (guard.Result, error) {
			asked <- a
			return guard.Result{Button: button}, err
		}
	}
	answer(1, nil)
	h, local := s.Handler(), s.LocalHandler(nil)

	if c := anon(h, "POST", "/api/auth/login", `{"name":"ana","password":"errada"}`).Code; c != 401 || len(asked) != 0 {
		t.Fatal("senha errada nao pode abrir aviso no projetor", c, len(asked))
	}

	id := askLogin(t, s, h)
	st, ck := loginResult(h, id)
	if st != gOK || len(ck) != 2 { // sessao + aparelho lembrado
		t.Fatal("autorizar no aviso", st, ck)
	}
	if a := <-asked; a.Buttons[0] != "Negar" || !strings.Contains(a.Message, "ana") {
		t.Fatalf("Negar deve vir em foco: %+v", a)
	}
	if st, _ := loginResult(h, id); st != "404" {
		t.Fatal("a sessao so pode ser entregue uma vez", st)
	}

	answer(0, nil)
	if st, ck := loginResult(h, askLogin(t, s, h)); st != gDenied || len(ck) != 0 {
		t.Fatal("negar", st, ck)
	}
	<-asked

	// sem resposta, ou sem conseguir abrir o aviso: fica pendente e o app decide depois
	for _, e := range []error{nil, errors.New("sem APK")} {
		answer(-1, e)
		id = askLogin(t, s, h)
		<-asked
		if st, _ := loginResult(h, id); st != gApproval {
			t.Fatal("ignorado deveria ficar pendente", st)
		}
		var p []approval
		json.Unmarshal(anon(local, "GET", "/admin/logins", "").Body.Bytes(), &p)
		if len(p) != 1 || p[0].ID != id || p[0].User != "ana" { // pedir de novo substitui
			t.Fatalf("pendentes: %+v", p)
		}
	}
	if c := anon(local, "POST", "/admin/logins/"+id, `{"ok":true}`).Code; c != 204 {
		t.Fatal("aprovar depois", c)
	}
	if c := anon(local, "POST", "/admin/logins/"+id, `{"ok":false}`).Code; c != 404 {
		t.Fatal("ja respondido", c)
	}
	if st, ck := loginResult(h, id); st != gOK || len(ck) != 2 {
		t.Fatal("aprovado depois", st)
	}

	// senha trocada: pedido antigo nao vale mais, nem ja autorizado
	id = askLogin(t, s, h)
	anon(local, "POST", "/admin/logins/"+id, `{"ok":true}`)
	anon(local, "POST", "/admin/root/password", `{"password":"segredo1"}`)
	if st, _ := loginResult(h, id); st != "404" {
		t.Fatal("pedido sobreviveu a troca de senha", st)
	}

	// desligado no app: entra direto
	anon(local, "POST", "/admin/server", `{"approveLogins":false}`)
	if c := anon(h, "POST", "/api/auth/login", anaQR(s)).Code; c != 204 {
		t.Fatal("aprovacao desligada", c)
	}
}

func TestPedidosTemLimiteEPrazo(t *testing.T) {
	var x approvals
	now := time.Now()
	for i := range approvalMax {
		if _, err := x.add(approval{User: "u" + strconv.Itoa(i), Method: "senha"}, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := x.add(approval{User: "mais"}, now); err == nil {
		t.Fatal("deveria limitar")
	}
	if n := len(x.pending(now.Add(approvalTTL + time.Minute))); n != 0 {
		t.Fatal("pedidos vencidos", n)
	}
}

func TestGoogleIgnoradoFicaPendente(t *testing.T) {
	s, _, _ := newTest(t)
	s.Google = fakeG{sub: "s9"}
	s.Ask = func(context.Context, guard.Alert, []byte) (guard.Result, error) { return guard.Result{Button: -1}, nil }
	go func() { // o app aprova assim que o pedido aparece
		for range 100 {
			if p := s.appr.pending(s.Now()); len(p) == 1 && p[0].Detail == "bia@gmail.com" {
				time.Sleep(50 * time.Millisecond)
				s.appr.decide(p[0].ID, gOK, s.Now())
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	h := s.Handler()
	var st struct{ ID string }
	json.Unmarshal(anon(h, "POST", "/api/auth/google/start", "").Body.Bytes(), &st)
	seen := map[string]bool{}
	for range 100 {
		var b struct{ Status string }
		json.Unmarshal(anon(h, "GET", "/api/auth/google/"+st.ID, "").Body.Bytes(), &b)
		seen[b.Status] = true
		if b.Status == gOK || b.Status == gPair {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !seen[gWaiting] || !seen[gPair] {
		t.Fatal("esperava pendente e depois autorizado", seen)
	}
}

func TestServidorPortaEHTTPS(t *testing.T) {
	s, _, _ := newTest(t)
	s.Addr = "127.0.0.1:8300"
	s.Handler()
	local := s.LocalHandler(nil)
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	used := busy.Addr().(*net.TCPAddr).Port
	for _, p := range []int{0, 70000, used} {
		if c := anon(local, "POST", "/admin/server", `{"port":`+strconv.Itoa(p)+`}`).Code; c != 400 {
			t.Fatal("porta ruim aceita", p, c)
		}
	}
	busy.Close()
	if c := anon(local, "POST", "/admin/server", `{"port":`+strconv.Itoa(used)+`,"https":false}`).Code; c != 204 {
		t.Fatal(c)
	}
	v := s.Config.Get().Server
	if v.Port != used || v.HTTPS != "off" || !v.ApproveLogins {
		t.Fatalf("so os campos enviados mudam: %+v", v)
	}

	// o painel web grava o resto da config, nunca esta parte
	do(s.Handler(), "PUT", "/api/settings", `{"idle":{"minutes":9},"server":{"port":1,"readOnly":true}}`)
	if g := s.Config.Get(); g.Server != v || g.Idle.Minutes != 9 {
		t.Fatalf("painel mudou a parte do projetor: %+v", g)
	}
}

func TestModoSoLeitura(t *testing.T) {
	s, _, now := newTest(t)
	*now = now.Add(time.Minute)
	s.Auth.AddUser("bia", "segredo2", auth.Admin, false)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	s.Config.Update(func(v *settings.Values) { v.Server.ReadOnly = true })
	h := s.Handler()
	bia := func(method, path, upgrade string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(`{"key":"home"}`))
		r.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
		if upgrade != "" {
			r.Header.Set("Upgrade", upgrade)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range [][2]string{{"POST", "/api/input/key"}, {"PUT", "/api/settings"}, {"POST", "/api/rota-que-ainda-nao-existe"}, {"DELETE", "/api/schedule"}} {
		if got := bia(c[0], c[1], ""); got != 403 {
			t.Fatal(c, got)
		}
	}
	if got := bia("GET", "/api/share/ws", "websocket"); got != 403 {
		t.Fatal("compartilhar tela muda o projetor", got)
	}
	if got := bia("GET", "/api/state", ""); got != 200 {
		t.Fatal("ver continua liberado", got)
	}
	r := httptest.NewRequest("POST", "/api/games/rooms", nil)
	r.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var room struct{ Code string }
	json.Unmarshal(w.Body.Bytes(), &room)
	if w.Code != 200 || room.Code == "" {
		t.Fatal("jogos continuam", w.Code, w.Body)
	}
	if got := bia("POST", "/api/games/room/"+room.Code+"/project", ""); got != 403 {
		t.Fatal("projetar a sala muda o projetor", got)
	}
	if got := do(h, "POST", "/api/input/key", `{"key":"home"}`).Code; got != 204 {
		t.Fatal("root nao e bloqueado", got)
	}
	s.Config.Update(func(v *settings.Values) { v.Server.ReadOnly = false })
	if got := bia("POST", "/api/input/key", ""); got != 204 {
		t.Fatal("desligado", got)
	}
}

func TestCookieSemHTTPSTemOutroNome(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	for tls, name := range map[bool]string{true: cookieName, false: plainCookie} {
		s.TLS = tls
		ck := anon(h, "POST", "/api/auth/login", anaQR(s)).Result().Cookies()
		if len(ck) != 2 || ck[0].Name != name || ck[0].Secure != tls {
			t.Fatalf("tls=%v: %+v", tls, ck)
		}
		r := httptest.NewRequest("GET", "/api/auth/me", nil)
		r.AddCookie(ck[0])
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal("sessao nao valeu", tls, w.Code)
		}
	}
}

type fakeUpdate struct{ installed int }

func (f *fakeUpdate) Latest(context.Context) (update.Release, error) {
	return update.Release{Tag: "v1.1.0", Notes: "novidades"}, nil
}
func (f *fakeUpdate) Install(context.Context, update.Release) error { f.installed++; return nil }

func TestLogsEAtualizacao(t *testing.T) {
	s, _, _ := newTest(t)
	s.Logs = &logbuf.Buffer{Max: 10}
	s.Logs.Write([]byte("primeira\nsegunda\n"))
	f := &fakeUpdate{}
	s.Update, s.Version = f, "v1.0.0"
	local := s.LocalHandler(nil)
	if b := anon(local, "GET", "/admin/logs", "").Body.String(); !strings.HasPrefix(b, `["segunda","primeira"]`) {
		t.Fatal(b)
	}
	if b := anon(local, "GET", "/admin/update", "").Body.String(); !strings.Contains(b, `"newer":true`) || !strings.Contains(b, "novidades") {
		t.Fatal(b)
	}
	if r := anon(local, "POST", "/admin/update", ""); r.Code != 200 || f.installed != 1 {
		t.Fatal(r.Code, r.Body)
	}
	for v, code := range map[string]int{"v1.1.0": 409, "dev": 502} {
		s.Version = v
		if r := anon(local, "POST", "/admin/update", ""); r.Code != code || f.installed != 1 {
			t.Fatal("nao deveria instalar", v, r.Code)
		}
	}
	s.LocalPeer = func(*http.Request) bool { return false }
	for _, p := range []string{"/admin/logs", "/admin/logins", "/admin/update"} {
		if c := anon(s.LocalHandler(nil), "GET", p, "").Code; c != 403 {
			t.Fatal("outro app leu", p, c)
		}
	}
}
