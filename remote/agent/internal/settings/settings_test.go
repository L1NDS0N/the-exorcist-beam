package settings

import (
	"path/filepath"
	"testing"
)

func TestPadraoDesligadoEPersiste(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.json")
	s, _ := New(f)
	if s.Get().LightHistory {
		t.Fatal("historico deve vir desligado")
	}
	got := false
	s.OnChange(func(v Values) { got = v.LightHistory })
	s.Set(Values{LightHistory: true})
	s2, _ := New(f)
	if !got || !s2.Get().LightHistory {
		t.Fatal("nao avisou ou nao persistiu")
	}
}
