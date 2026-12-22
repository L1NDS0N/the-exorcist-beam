package apps

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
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
