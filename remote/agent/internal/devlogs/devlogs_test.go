package devlogs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func store(dir string, cleared *bool) *Store {
	return &Store{Groups: []Group{
		{ID: "logd", Dir: filepath.Join(dir, "logd"), Match: func(n string) bool { return strings.HasPrefix(n, "logcat") },
			AfterClear: func(context.Context) { *cleared = true }},
		{ID: "agent", Dir: filepath.Join(dir, "tmp"), Match: func(n string) bool { return strings.HasPrefix(n, "hy300d.log") }, Keep: "hy300d.log"},
		{ID: "anr", Dir: filepath.Join(dir, "anr")},
		{ID: "missing", Dir: filepath.Join(dir, "nao-existe")},
	}}
}

func TestSizesEClear(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "logd", "logcat"), 100)
	write(t, filepath.Join(dir, "logd", "logcat.001"), 50)
	write(t, filepath.Join(dir, "logd", "event-log-tags"), 7)
	write(t, filepath.Join(dir, "tmp", "hy300d.log"), 30)
	write(t, filepath.Join(dir, "tmp", "hy300d.log.1"), 20)
	write(t, filepath.Join(dir, "tmp", "hy300d"), 999)
	write(t, filepath.Join(dir, "anr", "traces.txt"), 10)
	write(t, filepath.Join(dir, "anr", "sub", "x"), 5)
	var cleared bool
	s := store(dir, &cleared)
	r := s.Sizes()
	got := map[string]int64{}
	for _, g := range r.Groups {
		got[g.ID] = g.Bytes
	}
	if got["logd"] != 150 || got["agent"] != 50 || got["anr"] != 15 || got["missing"] != 0 || r.Total != 215 {
		t.Fatalf("medidas: %v total %d", got, r.Total)
	}
	r = s.Clear(context.Background(), []string{"logd", "agent", "anr", "missing"})
	if r.Total != 0 || !cleared {
		t.Fatalf("depois de apagar: %+v cleared=%v", r, cleared)
	}
	for _, keep := range []string{"logd/event-log-tags", "tmp/hy300d", "tmp/hy300d.log", "anr"} {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Errorf("%s sumiu: %v", keep, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "tmp", "hy300d.log.1")); !os.IsNotExist(err) {
		t.Error("log rotacionado ficou")
	}
}

func TestClearSoOPedido(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "anr", "a"), 10)
	write(t, filepath.Join(dir, "logd", "logcat"), 10)
	var cleared bool
	r := store(dir, &cleared).Clear(context.Background(), []string{"anr"})
	if r.Total != 10 || cleared {
		t.Fatalf("apagou demais: %+v", r)
	}
}

func TestCap(t *testing.T) {
	p := filepath.Join(t.TempDir(), "hy300d.log")
	write(t, p, 10)
	if Cap(p, 10) {
		t.Fatal("zerou no limite")
	}
	if !Cap(p, 5) {
		t.Fatal("nao zerou")
	}
	if i, _ := os.Stat(p); i.Size() != 0 {
		t.Fatal("tamanho", i.Size())
	}
	if Cap(filepath.Join(t.TempDir(), "x"), 1) {
		t.Fatal("arquivo inexistente")
	}
}

func TestAppDataSeparaOGrande(t *testing.T) {
	d := t.TempDir()
	for n, size := range map[string]int{"users.json": 10, "apps/icons/a.png": 20, "media/x.mp4": 40} {
		p := filepath.Join(d, n)
		_ = os.MkdirAll(filepath.Dir(p), 0o700)
		_ = os.WriteFile(p, make([]byte, size), 0o600)
	}
	if a := AppData(d); a[0].Bytes != 10 || a[1].Bytes != 20 || a[2].Bytes != 40 {
		t.Fatalf("%+v", a)
	}
}
