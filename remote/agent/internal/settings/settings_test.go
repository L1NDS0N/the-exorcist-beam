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

func TestPadroesEValidacao(t *testing.T) {
	s, _ := New("")
	v := s.Get()
	if !v.Idle.Enabled || v.Idle.Minutes != 5 || !v.Thermal.Enabled || v.Thermal.NoReplySeconds != 60 {
		t.Fatalf("padroes: %+v", v)
	}
	v.Idle.Minutes, v.Thermal.LimitC = 0, 500
	s.Set(v)
	if g := s.Get(); g.Idle.Minutes != 1 || g.Thermal.LimitC != 110 {
		t.Fatalf("validacao: %+v", g)
	}
}
