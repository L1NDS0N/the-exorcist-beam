package stats

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAcumulaEViraODia(t *testing.T) {
	tr := New("")
	base := time.Date(2026, 12, 21, 23, 59, 0, 0, time.UTC)
	tr.Observe(base, true)
	tr.Observe(base.Add(60*time.Second), true)  // 60 s no dia 21
	tr.Observe(base.Add(120*time.Second), false) // 60 s no dia 22, luz acesa no intervalo
	tr.Observe(base.Add(180*time.Second), false) // 60 s no dia 22, luz apagada
	d := tr.Days(10)
	if len(d) != 2 || d[0].OnSec != 60 || d[0].LightSec != 60 || d[1].OnSec != 120 || d[1].LightSec != 60 {
		t.Fatalf("got %+v", d)
	}
}

func TestIgnoraBuracos(t *testing.T) {
	tr := New("")
	base := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	tr.Observe(base, true)
	tr.Observe(base.Add(3*time.Hour), true) // agente ficou parado: nao conta
	if d := tr.Days(1); len(d) != 0 {
		t.Fatalf("got %+v", d)
	}
}

func TestPersiste(t *testing.T) {
	p := filepath.Join(t.TempDir(), "stats.json")
	tr := New(p)
	base := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	tr.Observe(base, true)
	tr.Observe(base.Add(90*time.Second), true)
	if err := tr.Save(); err != nil {
		t.Fatal(err)
	}
	if d := New(p).Days(1); len(d) != 1 || d[0].LightSec != 90 {
		t.Fatalf("got %+v", d)
	}
}
