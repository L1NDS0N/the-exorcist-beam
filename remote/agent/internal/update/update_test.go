package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func arm(tail string) []byte {
	b := make([]byte, 20)
	copy(b, "\x7fELF\x01")
	b[18] = 40
	return append(b, tail...)
}

func serve(t *testing.T, bin []byte, sum string) *Updater {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"tag_name":"v1.1.0","body":"novidades","assets":[{"name":"hy300d","browser_download_url":"` + srv.URL + `/bin"},{"name":"SHA256SUMS","browser_download_url":"` + srv.URL + `/sums"}]}`))
	})
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) { w.Write(bin) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("00  the-exorcist-beam.apk\n" + sum + "  hy300d\n"))
	})
	p := filepath.Join(t.TempDir(), "hy300d")
	os.WriteFile(p, []byte("antigo"), 0o755)
	return &Updater{API: srv.URL, HTTP: srv.Client(), Bin: p}
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func TestInstalaEGuardaOAnterior(t *testing.T) {
	bin := arm("novo")
	u := serve(t, bin, sum(bin))
	rel, err := u.Latest(context.Background())
	if err != nil || rel.Tag != "v1.1.0" || rel.Notes != "novidades" {
		t.Fatal(rel, err)
	}
	if err := u.Install(context.Background(), rel); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(u.Bin)
	old, _ := os.ReadFile(u.Bin + ".old")
	st, _ := os.Stat(u.Bin)
	if string(got) != string(bin) || string(old) != "antigo" || st.Mode().Perm()&0o100 == 0 {
		t.Fatalf("troca: %q %q %v", got, old, st.Mode())
	}
	if _, err := os.Stat(u.Bin + ".new"); err == nil {
		t.Fatal("sobrou o temporario")
	}
	if err := u.Install(context.Background(), rel); err != ErrDone {
		t.Fatal("instalar de novo apagaria o .old bom", err)
	}
}

func TestRecusaArquivoErrado(t *testing.T) {
	x86 := arm("x")
	x86[18] = 62
	for name, u := range map[string]*Updater{
		"soma errada":    serve(t, arm("novo"), sum([]byte("outro"))),
		"outro processo": serve(t, x86, sum(x86)),
	} {
		rel, _ := u.Latest(context.Background())
		if err := u.Install(context.Background(), rel); err == nil {
			t.Fatal(name, "aceito")
		}
		if b, _ := os.ReadFile(u.Bin); string(b) != "antigo" {
			t.Fatal(name, "mexeu no agente atual")
		}
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		l, c string
		want bool
	}{{"v1.1.0", "v1.0.9", true}, {"v1.0.0", "v1.0.0", false}, {"v1.0.0", "v1.1.0", false}, {"v1.10.0", "v1.9.0", true}, {"v1.2.0", "v1.2.0-rc1", true}} {
		if got, err := Newer(c.l, c.c); err != nil || got != c.want {
			t.Fatal(c, got, err)
		}
	}
	if _, err := Newer("v1.0.0", "dev"); err != ErrDev {
		t.Fatal("versao compilada a mao nao compara", err)
	}
}
