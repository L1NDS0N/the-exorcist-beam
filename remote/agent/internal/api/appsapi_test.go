package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
)

// scripted responde por prefixo com saida e erro (o device.Fake nao devolve erros).
type scripted struct {
	mu    sync.Mutex
	outs  map[string]string
	errs  map[string]error
	calls []string
}

func (f *scripted) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	cmd := name + " " + strings.Join(args, " ")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, cmd)
	best := ""
	for k := range f.outs {
		if strings.HasPrefix(cmd, k) && len(k) > len(best) {
			best = k
		}
	}
	for k := range f.errs {
		if strings.HasPrefix(cmd, k) && len(k) > len(best) {
			best = k
		}
	}
	return []byte(f.outs[best]), f.errs[best]
}

const leanback = "cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LEANBACK_LAUNCHER "
const launcher = "cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER "

func appsServer(t *testing.T, f *scripted) *Server {
	s, _, _ := newTest(t)
	s.Runner = f
	// catalogo vazio/quebrado: o APK nao respondeu (o painel mostra a lista guardada no navegador)
	s.Apps = apps.NewCatalog(func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("sem APK") }, s.Now)
	s.Usage = apps.NewUsage("")
	return s
}

func TestOpenAppResolvesLauncherOnceAndStarts(t *testing.T) {
	f := &scripted{outs: map[string]string{
		leanback + "com.android.chrome": "No activity found\n",
		launcher + "com.android.chrome": "priority=0 preferredOrder=0 match=0x108000 specificIndex=-1 isDefault=true\ncom.android.chrome/com.google.android.apps.chrome.Main\n",
		"am start":                      "Starting: Intent { cmp=com.android.chrome/... }\n",
	}}
	s := appsServer(t, f)
	h := s.Handler()
	for i := 0; i < 2; i++ {
		if rec := do(h, "POST", "/api/apps/com.android.chrome/open", ""); rec.Code != http.StatusNoContent {
			t.Fatalf("abrir #%d: %d %s", i, rec.Code, rec.Body)
		}
	}
	resolves, starts := 0, 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "cmd package resolve-activity") {
			resolves++
		}
		if c == "am start -a android.intent.action.MAIN -f 0x10200000 -n com.android.chrome/com.google.android.apps.chrome.Main" {
			starts++
		}
		if strings.HasPrefix(c, "monkey") {
			t.Fatalf("nao devia usar monkey: %v", f.calls)
		}
	}
	if resolves != 2 || starts != 2 {
		t.Fatalf("resolve so na 1a vez (2 categorias) e abre 2x: %v", f.calls)
	}
}

func TestOpenAppLeanbackFirst(t *testing.T) {
	f := &scripted{outs: map[string]string{
		leanback + "com.android.rockchip.camera2": "priority=0\ncom.android.rockchip.camera2/.RockchipCamera2\n",
	}}
	s := appsServer(t, f)
	if rec := do(s.Handler(), "POST", "/api/apps/com.android.rockchip.camera2/open", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if last := f.calls[len(f.calls)-1]; !strings.HasSuffix(last, "-n com.android.rockchip.camera2/.RockchipCamera2") {
		t.Fatal(f.calls)
	}
}

func TestOpenAppNotLaunchable404(t *testing.T) {
	f := &scripted{outs: map[string]string{"cmd package resolve-activity": "No activity found\n"}}
	s := appsServer(t, f)
	rec := do(s.Handler(), "POST", "/api/apps/com.nao.existe/open", "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "não instalado") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestOpenAppAmErrorShowsReasonAndForgetsCache(t *testing.T) {
	f := &scripted{outs: map[string]string{
		leanback + "a.b": "a.b/.Main\n",
		"am start":       "Starting: Intent { cmp=a.b/.Main }\nError type 3\nError: Activity class {a.b/a.b.Main} does not exist.\n",
	}}
	s := appsServer(t, f)
	rec := do(s.Handler(), "POST", "/api/apps/a.b/open", "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Error type 3") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if _, ok := s.launchers["a.b"]; ok {
		t.Fatal("cache devia ser esquecido apos falha")
	}
}

func TestOpenAppFallsBackToMonkey(t *testing.T) {
	f := &scripted{
		errs: map[string]error{"cmd package": errors.New("exit status 255"), "monkey -p a.b -c android.intent.category.LEANBACK_LAUNCHER": errors.New("exit status 252")},
		outs: map[string]string{"monkey -p a.b -c android.intent.category.LEANBACK_LAUNCHER": "** No activities found to run, monkey aborted.\n", "monkey -p a.b -c android.intent.category.LAUNCHER": "Events injected: 1\n"},
	}
	s := appsServer(t, f)
	if rec := do(s.Handler(), "POST", "/api/apps/a.b/open", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("%d %s %v", rec.Code, rec.Body, f.calls)
	}
}

func TestOpenAppInvalidPackage(t *testing.T) {
	s := appsServer(t, &scripted{})
	if rec := do(s.Handler(), "POST", "/api/apps/a;rm/open", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d", rec.Code)
	}
}

func TestActionAmErrorIsReported(t *testing.T) {
	f := &scripted{outs: map[string]string{"am start -n com.android.rockchip.camera2": "Starting: Intent\nError: Activity not started, unable to resolve Intent\n"}}
	s := appsServer(t, f)
	rec := do(s.Handler(), "POST", "/api/action", `{"name":"hdmi"}`)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "unable to resolve") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	f.outs = map[string]string{"am start": "Starting: Intent { act=android.settings.SETTINGS }\n"}
	if rec := do(s.Handler(), "POST", "/api/action", `{"name":"settings"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
