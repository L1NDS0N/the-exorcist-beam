package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/gauth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

type fakeG struct{ sub string }

func (f fakeG) Start(context.Context) (gauth.Device, error) {
	return gauth.Device{DeviceCode: "dc", UserCode: "ABCD-EFGH", VerificationURL: "https://www.google.com/device", ExpiresIn: 60, Interval: 0}, nil
}
func (f fakeG) Poll(context.Context, string) (gauth.Identity, error) {
	return gauth.Identity{Sub: f.sub, Email: "bia@gmail.com", Verified: true, Name: "Bia"}, nil
}

func googleLogin(t *testing.T, s *Server) (status string, cookie bool) {
	st, c, _, _ := googleLoginDev(t, s, nil)
	return st, c
}

// googleLoginDev: Google e, num aparelho novo, o QR do projetor (paired diz se precisou).
func googleLoginDev(t *testing.T, s *Server, dev *http.Cookie) (status string, cookie, paired bool, devOut *http.Cookie) {
	h := s.Handler()
	send := func(method, url, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if dev != nil {
			req.AddCookie(dev)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	rec := send("POST", "/api/auth/google/start", "")
	var st struct{ ID, Code string }
	json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Code != "ABCD-EFGH" {
		t.Fatal("start", rec.Code, rec.Body.String())
	}
	for i := 0; i < 50; i++ {
		r := send("GET", "/api/auth/google/"+st.ID, "")
		var b struct{ Status string }
		json.Unmarshal(r.Body.Bytes(), &b)
		if b.Status == gPair {
			if len(r.Result().Cookies()) > 0 {
				t.Fatal("sessao antes do QR")
			}
			if w := send("POST", "/api/auth/google/"+st.ID+"/pair", `{"code":"999999x"}`); w.Code != 401 {
				t.Fatal("codigo errado aceito", w.Code)
			}
			p := s.Auth.StartPairing()
			w := send("POST", "/api/auth/google/"+st.ID+"/pair", `{"secret":"`+p.Secret+`"}`)
			if w.Code != 204 {
				t.Fatal("pair", w.Code, w.Body.String())
			}
			for _, c := range w.Result().Cookies() {
				if strings.HasPrefix(c.Name, deviceCookie) {
					devOut = c
				}
			}
			return gOK, true, true, devOut
		}
		if b.Status != gPending && b.Status != gApproval {
			return b.Status, len(r.Result().Cookies()) > 0, false, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("nao terminou")
	return
}

func TestGoogleAutorizarBloquearCancelar(t *testing.T) {
	s, _, _ := newTest(t)
	button := 0
	asked := 0
	s.Ask = func(_ context.Context, a guard.Alert, _ []byte) (guard.Result, error) {
		asked++
		if a.Buttons[0] != "Cancelar" {
			t.Error("Cancelar deve ser o padrao (primeiro botao)")
		}
		return guard.Result{Button: button}, nil
	}
	s.Google = fakeG{sub: "s1"}
	if st, c := googleLogin(t, s); st != gDenied || c {
		t.Fatal("cancelar", st, c)
	}
	button = 1
	if st, c := googleLogin(t, s); st != gOK || !c {
		t.Fatal("autorizar", st, c)
	}
	if st, c := googleLogin(t, s); st != gOK || !c || asked != 2 {
		t.Fatal("conta conhecida entra sem perguntar de novo", st, asked)
	}
	// aparelho lembrado pula so o QR; o Google continua sendo pedido
	_, _, paired, dev := googleLoginDev(t, s, nil)
	if !paired || dev == nil {
		t.Fatal("aparelho novo deveria pedir o QR")
	}
	if st, c, paired, _ := googleLoginDev(t, s, dev); st != gOK || !c || paired {
		t.Fatal("aparelho lembrado", st, c, paired)
	}
	s.Google = fakeG{sub: "s2"}
	button = 2
	if st, _ := googleLogin(t, s); st != gBlocked {
		t.Fatal("bloquear", st)
	}
	button = 1
	if st, _ := googleLogin(t, s); st != gBlocked || asked != 3 {
		t.Fatal("bloqueada nao pergunta mais", st, asked)
	}
}

// slowG segura o Start ate soltar e nunca conclui o Poll.
type slowG struct {
	fakeG
	gate  chan struct{}
	calls *atomic.Int32
	err   error
}

func (f slowG) Start(ctx context.Context) (gauth.Device, error) {
	f.calls.Add(1)
	if f.gate != nil {
		<-f.gate
	}
	if f.err != nil {
		return gauth.Device{}, f.err
	}
	d, _ := f.fakeG.Start(ctx)
	d.Interval, d.ExpiresIn = 1, 1
	return d, nil
}
func (f slowG) Poll(context.Context, string) (gauth.Identity, error) {
	return gauth.Identity{}, gauth.ErrPending
}

func googleStartFrom(h http.Handler, ip string) int {
	req := httptest.NewRequest("POST", "/api/auth/google/start", nil)
	req.RemoteAddr = ip + ":1000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}

func TestGooglePedidosJuntosRespeitamAsVagas(t *testing.T) {
	s, _, _ := newTest(t)
	s.Ask = func(context.Context, guard.Alert, []byte) (guard.Result, error) { return guard.Result{}, nil }
	gate, calls := make(chan struct{}), &atomic.Int32{}
	s.Google = slowG{gate: gate, calls: calls}
	h := s.Handler()
	var ok, full atomic.Int32
	var wg sync.WaitGroup
	for _, ip := range []string{"10.0.0.1", "10.0.0.1", "10.0.0.1", "10.0.0.1", "10.0.0.2", "10.0.0.2", "10.0.0.2", "10.0.0.2"} {
		wg.Go(func() {
			switch googleStartFrom(h, ip) {
			case 200:
				ok.Add(1)
			case 429:
				if full.Add(1) == 8-googleTotal { // os recusados respondem sem esperar o Google
					close(gate)
				}
			}
		})
	}
	wg.Wait()
	if ok.Load() != googleTotal || calls.Load() != googleTotal {
		t.Fatalf("%d abertos, %d chamadas ao Google", ok.Load(), calls.Load())
	}
}

func TestGoogleVagaPorIPEDevolvidaNaFalha(t *testing.T) {
	s, _, now := newTest(t)
	s.Ask = func(context.Context, guard.Alert, []byte) (guard.Result, error) { return guard.Result{}, nil }
	calls := &atomic.Int32{}
	s.Google = slowG{calls: calls, err: errors.New("fora do ar")}
	h := s.Handler()
	for i := range googlePerMin {
		if c := googleStartFrom(h, "10.0.0.1"); c != http.StatusBadGateway {
			t.Fatalf("pedido %d: %d (a vaga deveria voltar)", i, c)
		}
	}
	if c := googleStartFrom(h, "10.0.0.1"); c != http.StatusTooManyRequests || calls.Load() != googlePerMin {
		t.Fatalf("limite por minuto: %d, %d chamadas", c, calls.Load())
	}
	*now = now.Add(time.Minute)
	s.Google = slowG{calls: calls}
	for i, want := range []int{200, 200, 429} {
		if c := googleStartFrom(h, "10.0.0.1"); c != want {
			t.Fatalf("vaga %d do mesmo IP: %d", i, c)
		}
	}
	if c := googleStartFrom(h, "10.0.0.2"); c != 200 {
		t.Fatalf("outro IP deveria ter vaga: %d", c)
	}
}
