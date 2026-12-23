package apps

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)

func names(a []App) string {
	var s []string
	for _, x := range a {
		s = append(s, x.Package)
	}
	return strings.Join(s, ",")
}

func TestSemHistoricoUsaOrdemPadraoSoComInstalados(t *testing.T) {
	u := NewUsage("")
	got := u.Rank([]App{{"org.fdroid.fdroid", "F-Droid", 0, false}, {"io.hy300.painel", "Painel", 0, false}, {"com.amazon.amazonvideo.livingroom", "Prime", 0, false}, {"io.github.aedev.flow", "Flow", 0, false}, {"z.outro.app", "Zeta", 0, false}}, t0)
	if names(got) != "io.github.aedev.flow,com.amazon.amazonvideo.livingroom,org.fdroid.fdroid,z.outro.app" {
		t.Fatal(names(got))
	}
}

func TestMaisUsadosPrimeiroComDecaimento(t *testing.T) {
	f := filepath.Join(t.TempDir(), "u.json")
	u := NewUsage(f)
	list := []App{{"io.github.aedev.flow", "Flow", 0, false}, {"org.fdroid.fdroid", "F-Droid", 0, false}, {"com.amazon.amazonvideo.livingroom", "Prime", 0, false}}
	for i := 0; i < 5; i++ {
		u.Record("org.fdroid.fdroid", 1, t0.Add(-60*24*time.Hour), 0) // muito uso, mas antigo
	}
	u.Record("com.amazon.amazonvideo.livingroom", 1, t0, 0)
	got := NewUsage(f).Rank(list, t0) // tambem confere persistencia
	if names(got)[:len("com.amazon")] != "com.amazon" {
		t.Fatalf("uso recente deveria vencer uso antigo: %s", names(got))
	}
}

func TestIntervaloMinimoEPacoteInvalido(t *testing.T) {
	u := NewUsage("")
	u.Record("org.fdroid.fdroid", 0.2, t0, 5*time.Minute)
	u.Record("org.fdroid.fdroid", 0.2, t0.Add(time.Minute), 5*time.Minute)
	u.Record("rm -rf /", 1, t0, 0)
	got := u.Rank([]App{{"org.fdroid.fdroid", "F", 0, false}}, t0.Add(time.Minute))
	if got[0].Score != 0.2 {
		t.Fatalf("contou observacao repetida: %v", got[0].Score)
	}
	if ValidPackage("a.b;reboot") || ValidPackage("../x") || !ValidPackage("com.netflix.ninja") {
		t.Fatal("validacao de pacote")
	}
}

func TestCatalogoLeDumpDoAPK(t *testing.T) {
	gen := t0.UnixMilli()
	calls := 0
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		calls++
		if name == "cat" {
			b, _ := json.Marshal(dump{Generated: gen, Apps: []App{{Package: "org.fdroid.fdroid", Label: "F-Droid"}, {Package: "x;y", Label: "mal"}}})
			return b, nil
		}
		return nil, nil
	}
	c := NewCatalog(run, func() time.Time { return t0 })
	l, err := c.List(context.Background())
	if err != nil || len(l) != 1 || l[0].Label != "F-Droid" {
		t.Fatal(l, err)
	}
	n := calls
	c.List(context.Background())
	if calls != n {
		t.Fatal("deveria usar o cache")
	}
}

func TestCatalogoPrefereAppProcess(t *testing.T) {
	var cats []string
	broadcast := false
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		switch name {
		case "sh":
			return []byte("ok\n"), nil
		case "am":
			broadcast = true
		case "cat":
			cats = append(cats, args[0])
			b, _ := json.Marshal(dump{Generated: t0.UnixMilli(), Apps: []App{{Package: "org.fdroid.fdroid", Label: "F-Droid"}}})
			return b, nil
		}
		return nil, nil
	}
	c := NewCatalog(run, func() time.Time { return t0 })
	c.Out = "/data/local/tmp/hy300d-data/apps"
	if l, err := c.List(context.Background()); err != nil || len(l) != 1 {
		t.Fatal(l, err)
	}
	c.Icon(context.Background(), "org.fdroid.fdroid")
	if broadcast || len(cats) != 2 || cats[0] != c.Out+"/apps.json" || cats[1] != c.Out+"/icons/org.fdroid.fdroid.png" {
		t.Fatal(broadcast, cats)
	}
}

func TestCatalogoUsaListaAntigaSeAPKNaoResponde(t *testing.T) {
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		if name == "cat" {
			b, _ := json.Marshal(dump{Generated: 1, Apps: []App{{Package: "com.amazon.amazonvideo.livingroom", Label: "Prime Video"}}})
			return b, nil
		}
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := NewCatalog(run, func() time.Time { return t0 })
	l, err := c.List(ctx)
	if err != nil || len(l) != 1 || l[0].Label != "Prime Video" {
		t.Fatal(l, err)
	}
}

type fakeAPK struct {
	mu      sync.Mutex
	gen     int64
	label   string
	bcasts  int
	block   chan struct{}
	running int
	maxRun  int
}

func (f *fakeAPK) run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch name {
	case "am":
		f.bcasts++
		f.running++
		if f.running > f.maxRun {
			f.maxRun = f.running
		}
		if b := f.block; b != nil {
			f.mu.Unlock()
			<-b
			f.mu.Lock()
		}
		f.gen = time.Now().UnixMilli() + 5000
		f.running--
	case "cat":
		b, _ := json.Marshal(dump{Generated: f.gen, Apps: []App{{Package: "org.fdroid.fdroid", Label: f.label}}})
		return b, nil
	}
	return nil, nil
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("tempo esgotado")
}

func TestCatalogoServeVencidaNaHoraESingleFlight(t *testing.T) {
	f := &fakeAPK{gen: 1, label: "Disco", block: make(chan struct{})}
	c := NewCatalog(f.run, time.Now)
	if !c.LoadCached(context.Background()) {
		t.Fatal("deveria ler o apps.json do disco")
	}
	for i := 0; i < 5; i++ {
		begin := time.Now()
		l, err := c.List(context.Background())
		if err != nil || len(l) != 1 || l[0].Label != "Disco" || time.Since(begin) > 100*time.Millisecond {
			t.Fatal(l, err)
		}
	}
	waitFor(t, func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.bcasts > 0 })
	c.List(context.Background())
	f.mu.Lock()
	f.label = "Novo"
	n := f.bcasts
	f.mu.Unlock()
	if n != 1 {
		t.Fatal("regeneracoes:", n)
	}
	close(f.block)
	waitFor(t, func() bool { l, _ := c.List(context.Background()); return l[0].Label == "Novo" })
	if f.maxRun != 1 {
		t.Fatal("mais de uma regeneracao ao mesmo tempo")
	}
}

func TestCatalogoInvalidateForcaListaNova(t *testing.T) {
	f := &fakeAPK{label: "A"}
	c := NewCatalog(f.run, time.Now)
	if l, _ := c.List(context.Background()); l[0].Label != "A" {
		t.Fatal(l)
	}
	f.mu.Lock()
	f.label = "B"
	f.mu.Unlock()
	if l, _ := c.List(context.Background()); l[0].Label != "A" {
		t.Fatal("deveria usar o cache", l)
	}
	c.Invalidate()
	if l, _ := c.List(context.Background()); l[0].Label != "B" {
		t.Fatal("deveria regenerar apos Invalidate", l)
	}
}

// Regressao: o APK grava "h":1 (numero). Com Hidden bool o Unmarshal falhava e a
// fileira de apps do inicio sempre dava erro.
func TestCatalogoAceitaHNumericoDoAPK(t *testing.T) {
	js := `{"generated":1797978082978,"apps":[{"package":"io.github.aedev.flow","label":"Flow"},` +
		`{"package":"com.android.captiveportallogin","label":"CaptivePortalLogin","h":1},` +
		`{"package":"org.fdroid.fdroid","label":"F-Droid","h":0}]}`
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name == "cat" && strings.HasSuffix(args[0], "/apps.json") {
			return []byte(js), nil
		}
		return nil, context.Canceled
	}
	c := NewCatalog(run, time.Now)
	if !c.LoadCached(context.Background()) {
		t.Fatal("deveria aceitar o apps.json com h numerico")
	}
	l, err := c.List(context.Background())
	if err != nil || names(l) != "io.github.aedev.flow,org.fdroid.fdroid" {
		t.Fatal(names(l), err)
	}
	if len(c.All(context.Background())) != 3 {
		t.Fatal("All deveria ter os 3")
	}
	var f Flag
	if json.Unmarshal([]byte(`true`), &f) != nil || !f || json.Unmarshal([]byte(`"x"`), &f) == nil {
		t.Fatal("Flag")
	}
}

// Instalou um app com uma regeneracao ja em curso: a lista antiga nao pode passar por nova.
func TestCatalogoInvalidateDuranteRegeneracao(t *testing.T) {
	f := &fakeAPK{label: "A", block: make(chan struct{})}
	c := NewCatalog(f.run, time.Now)
	got := make(chan []App, 1)
	go func() { l, _ := c.List(context.Background()); got <- l }()
	waitFor(t, func() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.running == 1 })
	c.Invalidate()
	f.mu.Lock()
	b := f.block
	f.block = nil
	f.mu.Unlock()
	close(b)
	<-got
	if _, err := c.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.bcasts != 2 {
		t.Fatalf("deveria regenerar de novo apos o Invalidate: %d", f.bcasts)
	}
}

func TestUsoEsquecidoSaiDoArquivo(t *testing.T) {
	f := filepath.Join(t.TempDir(), "u.json")
	u := NewUsage(f)
	t0 := time.Unix(1_800_000_000, 0)
	u.Record("org.velho", 1, t0, 0)
	u.Record("org.novo", 1, t0.Add(80*24*time.Hour), 0)
	if len(NewUsage(f).m) != 2 {
		t.Fatal("cedo demais para esquecer")
	}
	u.Record("org.novo", 1, t0.Add(120*24*time.Hour), 0)
	if m := NewUsage(f).m; len(m) != 1 || m["org.novo"].Score == 0 {
		t.Fatalf("%v", m)
	}
}
