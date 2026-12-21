package api

import (
	"context"
	"encoding/json"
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
	h := s.Handler()
	rec := anon(h, "POST", "/api/auth/google/start", "")
	var st struct{ ID, Code string }
	json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Code != "ABCD-EFGH" {
		t.Fatal("start", rec.Code, rec.Body.String())
	}
	for i := 0; i < 50; i++ {
		r := anon(h, "GET", "/api/auth/google/"+st.ID, "")
		var b struct{ Status string }
		json.Unmarshal(r.Body.Bytes(), &b)
		if b.Status != gPending && b.Status != gApproval {
			return b.Status, len(r.Result().Cookies()) > 0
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
