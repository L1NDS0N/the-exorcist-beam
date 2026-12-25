package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
)

type fakeRelease struct {
	fakeUpdate
	apk string
}

func (f *fakeRelease) FetchAPK(_ context.Context, _ update.Release, dst string) (string, error) {
	return "hash-novo", os.WriteFile(dst, []byte(f.apk), 0o644)
}

// newAuto: agente na v1.0.0 com a v1.1.0 publicada. log anota, em ordem, o que mexe no aparelho.
func newAuto(t *testing.T) (s *Server, f *fakeRelease, log func() string, note func(string)) {
	s, _, _ = newTest(t)
	f = &fakeRelease{apk: "PK"}
	s.Update, s.Version, s.TmpDir = f, "v1.0.0", t.TempDir()
	s.Runner = &device.Fake{Outputs: map[string][]byte{"pm install": []byte("Success")}}
	var mu sync.Mutex
	var l []string
	note = func(x string) { mu.Lock(); l = append(l, x); mu.Unlock() }
	log = func() string { mu.Lock(); defer mu.Unlock(); return strings.Join(l, ",") }
	yes := func(context.Context) bool { return true }
	s.Auto = &AutoUpdate{State: filepath.Join(t.TempDir(), "update.json"), Every: time.Millisecond, Idle: yes, Used: yes,
		Dark: func(context.Context) bool { return false }, Swap: func() error { note("troca"); return nil }}
	s.Exit = func() { note("sai") }
	s.Toast = func(title, _ string) { note(title) }
	return s, f, log, note
}

func TestAtualizaSozinhoSoParado(t *testing.T) {
	s, f, log, _ := newAuto(t)
	ctx := context.Background()
	rel, _ := f.Latest(ctx)

	busy, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	s.Auto.Idle = func(context.Context) bool { return false }
	if err := s.autoInstall(busy, rel); err != nil || f.installed != 0 || log() != "" {
		t.Fatal("em uso nao mexe em nada", err, f.installed, log())
	}
	cancel()

	calls := 0
	busy, cancel = context.WithTimeout(ctx, 30*time.Millisecond)
	s.Auto.Idle = func(context.Context) bool { calls++; return calls == 1 } // voltaram a usar durante o download
	if err := s.autoInstall(busy, rel); err != nil || f.installed != 1 || log() != "" {
		t.Fatal("baixa, mas nao reinicia com alguem usando", err, f.installed, log())
	}
	cancel()

	s.Auto.Idle = func(context.Context) bool { return true }
	if err := s.autoInstall(ctx, rel); err != nil || f.installed != 1 || log() != "troca,sai" {
		t.Fatal("na proxima parada so troca", err, f.installed, log())
	}
	if st := s.Auto.load(); st.Tag != "v1.1.0" || !st.Swapped {
		t.Fatalf("%+v", st)
	}
}

func TestAtualizaSozinhoDesligado(t *testing.T) {
	s, f, log, _ := newAuto(t)
	_ = s.Config.Update(func(v *settings.Values) { v.Server.AutoUpdate = false })
	rel, _ := f.Latest(context.Background())
	if err := s.autoInstall(context.Background(), rel); err != nil || f.installed != 0 || log() != "" {
		t.Fatal(err, f.installed, log())
	}
}

func TestVersaoNovaTerminaOServico(t *testing.T) {
	s, _, log, note := newAuto(t)
	s.Auto.save(autoState{Tag: "v1.1.0", Notes: "novidades", Swapped: true})
	s.Version = "v1.1.0"
	s.Auto.Dark = func(context.Context) bool { return true }
	s.Sleep = func(context.Context) error { note("apaga a luz"); return nil }
	s.autoFinish(context.Background())
	for i := 0; i < 100 && !strings.Contains(log(), "Atualizado"); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if log() != "apaga a luz,Atualizado para a v1.1.0" {
		t.Fatal(log())
	}
	if h := strings.Join(s.Runner.(*device.Fake).History(), "\n"); !strings.Contains(h, "pm install -r") || strings.Contains(h, "am start") {
		t.Fatal("instala sem abrir o app na frente", h)
	}
	if s.Auto.load() != (autoState{}) {
		t.Fatal("deveria estar concluida")
	}
}

func TestVersaoQueNaoSubiuNaoEntraDeNovo(t *testing.T) {
	s, f, log, _ := newAuto(t)
	s.Auto.save(autoState{Tag: "v1.1.0", Swapped: true}) // quem subiu foi a v1.0.0, de volta
	s.autoFinish(context.Background())
	rel, _ := f.Latest(context.Background())
	if err := s.autoInstall(context.Background(), rel); err != nil || f.installed != 0 {
		t.Fatal(err, f.installed)
	}
	for i := 0; i < 100 && log() == ""; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if log() != "Atualização" {
		t.Fatal(log())
	}
}
