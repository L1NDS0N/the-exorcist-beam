package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	bad := []struct{ name, args string }{
		{"shell", `{"cmd":"rm -rf /"}`},
		{"listar_pacotes", `{"filtro":"tudo; reboot"}`},
		{"listar_pacotes", `{}`},
		{"memoria", `{"x":1}`},
		{"desativar_pacote", `{"pacote":"com.adups.fota"}`},                         // sem motivo
		{"desativar_pacote", `{"pacote":"com.x; reboot","motivo":"m"}`},             // injecao
		{"desativar_pacote", `{"pacote":"com.android.systemui","motivo":"m"}`},      // protegido
		{"forcar_parada", `{"pacote":"com.android.providers.media","motivo":"m"}`}, // protegido
		{"otimizar", `{"opcao":"apagar_tudo","motivo":"m"}`},
		{"desativar_pacote", `"texto"`},
	}
	for _, b := range bad {
		if _, err := Validate(b.name, json.RawMessage(b.args)); err == nil {
			t.Errorf("deveria recusar %s %s", b.name, b.args)
		}
	}
	c, err := Validate("desativar_pacote", json.RawMessage(`{"pacote":"com.spocky.pro","motivo":"anúncios"}`))
	if err != nil || !c.Tool.Mutating || c.Pkg != "com.spocky.pro" {
		t.Fatal(c, err)
	}
	if c, err := Validate("estado_exorcismo", nil); err != nil || c.Tool.Mutating {
		t.Fatal(c, err)
	}
}

func TestExecSemShell(t *testing.T) {
	var calls []string
	d := Deps{Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		if name == "pm" && args[0] == "list" {
			return []byte("package:com.a.b\npackage:com.c.d\n"), nil
		}
		return nil, nil
	}}
	c, _ := Validate("listar_pacotes", json.RawMessage(`{"filtro":"terceiros"}`))
	out, err := Exec(context.Background(), d, c)
	if err != nil || len(out.(map[string]any)["pacotes"].([]string)) != 2 || calls[0] != "pm list packages -3" {
		t.Fatal(out, err, calls)
	}
	c, _ = Validate("otimizar", json.RawMessage(`{"opcao":"logd_256k","motivo":"RAM"}`))
	calls = nil
	if _, err := Exec(context.Background(), d, c); err != nil || calls[0] != "setprop persist.logd.size 256K" {
		t.Fatal(err, calls)
	}
}
