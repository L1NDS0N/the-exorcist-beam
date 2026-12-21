package exorcism

import (
	"os"
	"context"
	"strings"
	"testing"
)

func TestScanEApply(t *testing.T) {
	var calls []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		c := name + " " + strings.Join(args, " ")
		calls = append(calls, c)
		switch c {
		case "pm list packages":
			return []byte("package:com.adups.fota\npackage:com.android.toofifi\npackage:com.google.android.gms\npackage:io.github.aedev.flow\n"), nil
		case "pm list packages -d":
			return []byte("package:com.android.toofifi\n"), nil
		}
		return []byte("Package com.adups.fota new state: disabled-user"), nil
	}
	st, err := Scan(context.Background(), run)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Status{}
	for _, s := range st {
		got[s.Package] = s
	}
	if !got["com.adups.fota"].Active || got["com.android.toofifi"].Active || !got["com.android.toofifi"].Installed || got["com.android.fungo"].Installed {
		t.Fatal(got)
	}
	if got["com.google.android.gms"].Default {
		t.Fatal("Google nao deve vir marcado por padrao")
	}
	if _, err := Apply(context.Background(), run, []string{"com.adups.fota", "com.evil;reboot"}, true); err == nil {
		t.Fatal("aceitou pacote fora da lista")
	}
	calls = nil
	f, err := Apply(context.Background(), run, []string{"com.adups.fota"}, true)
	if err != nil || len(f) != 0 || calls[0] != "pm disable-user --user 0 com.adups.fota" {
		t.Fatal(calls, f, err)
	}
	calls = nil
	Apply(context.Background(), run, []string{"com.adups.fota"}, false)
	if calls[0] != "pm enable com.adups.fota" {
		t.Fatal(calls)
	}
}

// Os scripts avulsos (remote/tools) precisam ter exatamente a mesma lista do app.
func TestScriptsAvulsosComAMesmaLista(t *testing.T) {
	for _, f := range []string{"../../../tools/exorcismo.sh", "../../../tools/exorcismo.ps1"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range Known {
			if !strings.Contains(string(b), k.Package) {
				t.Errorf("%s nao tem %s", f, k.Package)
			}
		}
	}
}
