package appmgr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type rec struct {
	calls    []string
	installs int
}

func (r *rec) run(_ context.Context, name string, args ...string) ([]byte, error) {
	c := name + " " + strings.Join(args, " ")
	r.calls = append(r.calls, c)
	switch {
	case c == "pm list packages -3":
		return []byte("package:org.fdroid.fdroid\npackage:io.hy300.painel\n"), nil
	case c == "pm list packages -d":
		return []byte("package:com.android.chrome\n"), nil
	case strings.HasPrefix(c, "pm install"):
		r.installs++
		if r.installs == 1 {
			return []byte("Failure [INSTALL_FAILED_NO_MATCHING_ABIS]"), nil
		}
		return []byte("Success"), nil
	}
	return []byte("Success"), nil
}

func TestListaEProtecao(t *testing.T) {
	r := &rec{}
	l, err := List(context.Background(), r.run, map[string]string{"com.android.chrome": "Chrome", "org.fdroid.fdroid": "F-Droid"})
	if err != nil || len(l) != 3 || l[0].System || !l[2].System || l[2].Enabled {
		t.Fatal(l, err)
	}
	if err := Action(context.Background(), r.run, "io.hy300.painel", "uninstall", false); err == nil {
		t.Fatal("deveria proteger o proprio painel")
	}
	if err := Action(context.Background(), r.run, "x;reboot", "stop", false); err == nil {
		t.Fatal("pacote invalido")
	}
	r.calls = nil
	Action(context.Background(), r.run, "com.android.chrome", "uninstall", true)
	Action(context.Background(), r.run, "org.fdroid.fdroid", "uninstall", false)
	Action(context.Background(), r.run, "org.fdroid.fdroid", "cache", false)
	want := []string{"pm uninstall -k --user 0 com.android.chrome", "pm uninstall org.fdroid.fdroid", "cmd package clear --cache-only org.fdroid.fdroid"}
	if strings.Join(r.calls, "|") != strings.Join(want, "|") {
		t.Fatal(r.calls)
	}
}

func TestFDroidBuscaEInstalaTrocandoABI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch {
		case q.URL.Path == "/api/search_apps":
			w.Write([]byte(`{"apps":[{"name":"NewPipe","summary":"YouTube leve","icon":"https://x/i.png","url":"https://f-droid.org/en/packages/org.schabi.newpipe"},{"name":"mal","icon":"http://x","url":"https://f-droid.org/en/packages/x;rm"}]}`))
		case q.URL.Path == "/api/v1/packages/org.schabi.newpipe":
			w.Write([]byte(`{"suggestedVersionCode":1001,"packages":[{"versionName":"0.29","versionCode":1001},{"versionName":"0.29","versionCode":1002},{"versionName":"0.28","versionCode":990}]}`))
		case strings.HasPrefix(q.URL.Path, "/repo/"):
			w.Write([]byte(strings.Repeat("A", 4096)))
		}
	}))
	defer srv.Close()
	f := NewFDroid()
	f.Search, f.API = srv.URL, srv.URL
	h, err := f.Find(context.Background(), "newpipe")
	if err != nil || len(h) != 1 || h[0].Package != "org.schabi.newpipe" {
		t.Fatal(h, err)
	}
	r := &rec{}
	ver, err := f.Install(context.Background(), r.run, t.TempDir(), "org.schabi.newpipe")
	if err != nil || ver != "0.29" {
		t.Fatal(ver, err, r.calls)
	}
	if r.installs != 2 {
		t.Fatal("deveria tentar o outro versionCode da mesma versao", r.calls)
	}
}
