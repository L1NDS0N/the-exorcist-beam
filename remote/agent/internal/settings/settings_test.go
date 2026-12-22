package settings

import (
	"path/filepath"
	"testing"
)

func TestPersiste(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.json")
	s, _ := New(f)
	got := false
	s.OnChange(func(v Values) { got = v.Talk.Users })
	s.Set(Values{Talk: Talk{Users: true}})
	s2, _ := New(f)
	if !got || !s2.Get().Talk.Users {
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
