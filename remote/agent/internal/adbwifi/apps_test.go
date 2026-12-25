package adbwifi

import (
	"slices"
	"testing"
)

func TestAbrirAppNaTelaVirtual(t *testing.T) {
	if id := displayID("[server] INFO: New display: 1280x720/160 (id=12)"); id != "12" {
		t.Fatal(id)
	}
	if id := displayID("[server] INFO: Device: [motorola] moto g24 (Android 14)"); id != "" {
		t.Fatal(id)
	}
	var cmds []string
	m := &Manager{}
	if m.OpenApp("com.google.android.youtube/.Home") == nil {
		t.Fatal("abriu sem espelho")
	}
	m.ready("12", func(c string) (string, error) {
		cmds = append(cmds, c)
		if c == listLaunchers {
			return "3 activities found:\n  priority=0 preferredOrder=0\n  com.whatsapp/.Main\r\n  com.google.android.youtube/.app.Shell$Home\n  com.whatsapp/.Main\n  ruim; rm -rf/.x\n", nil
		}
		return "Starting: Intent { }", nil
	})
	if want := []string{"com.google.android.youtube/.app.Shell$Home", "com.whatsapp/.Main"}; !slices.Equal(m.Status().Apps, want) {
		t.Fatal(m.Status().Apps)
	}
	if err := m.OpenApp("com.google.android.youtube/.app.Shell$Home"); err != nil || cmds[1] != "am start --display 12 -n 'com.google.android.youtube/.app.Shell$Home'" {
		t.Fatal(err, cmds)
	}
	if m.OpenApp("outro/.App") == nil || len(cmds) != 2 {
		t.Fatal("aceitou app fora da lista")
	}
	m.forgetApps()
	if m.Status().Apps != nil || m.OpenApp("com.whatsapp/.Main") == nil {
		t.Fatal("a escolha deveria sumir com o espelho")
	}
}
