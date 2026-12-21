package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

func ran(calls []string, prefix string) bool {
	for _, c := range calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func TestAssistantConfirmacaoNoProjetor(t *testing.T) {
	s, f, _ := newTest(t)
	button, asked := 0, 0
	s.Ask = func(_ context.Context, a guard.Alert, _ []byte) (guard.Result, error) {
		asked++
		if a.Buttons[0] != "Negar" || a.Buttons[1] != "Permitir" {
			t.Errorf("Negar deve ser o padrao: %v", a.Buttons)
		}
		if !strings.Contains(a.Message, "com.spocky.pro") || !strings.Contains(a.Message, "ana") {
			t.Errorf("mensagem: %q", a.Message)
		}
		return guard.Result{Button: button}, nil
	}
	h := s.Handler()
	body := `{"name":"desativar_pacote","args":{"pacote":"com.spocky.pro","motivo":"anúncios"}}`
	var res struct {
		OK     bool `json:"ok"`
		Denied bool `json:"denied"`
	}
	for _, b := range []int{0, -1} { // negar e sem resposta
		button = b
		rec := do(h, "POST", "/api/assistant/tool", body)
		json.Unmarshal(rec.Body.Bytes(), &res)
		if res.OK || !res.Denied || ran(f.History(), "pm disable-user") {
			t.Fatal("negado nao pode executar", rec.Body.String(), f.History())
		}
	}
	button = 1
	rec := do(h, "POST", "/api/assistant/tool", body)
	json.Unmarshal(rec.Body.Bytes(), &res)
	if !res.OK || !ran(f.History(), "pm disable-user --user 0 com.spocky.pro") {
		t.Fatal("permitido deveria executar", rec.Body.String(), f.History())
	}
	// leitura nao pergunta
	n := asked
	if rec := do(h, "POST", "/api/assistant/tool", `{"name":"temperatura","args":{}}`); rec.Code != 200 || asked != n {
		t.Fatal(rec.Code, rec.Body.String())
	}
	// invalido: 400 e nem pergunta
	if rec := do(h, "POST", "/api/assistant/tool", `{"name":"shell","args":{"cmd":"reboot"}}`); rec.Code != 400 || asked != n {
		t.Fatal(rec.Code)
	}
	// sem Ask configurado: nega
	s.Ask = nil
	rec = do(s.Handler(), "POST", "/api/assistant/tool", body)
	if !strings.Contains(rec.Body.String(), `"denied":true`) {
		t.Fatal(rec.Body.String())
	}
}

func TestAssistantSoAdmin(t *testing.T) {
	s, _, _ := newTest(t)
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	old := testTok
	testTok = tok
	defer func() { testTok = old }()
	if rec := do(s.Handler(), "POST", "/api/assistant/tool", `{"name":"temperatura"}`); rec.Code != 403 {
		t.Fatal(rec.Code)
	}
}
