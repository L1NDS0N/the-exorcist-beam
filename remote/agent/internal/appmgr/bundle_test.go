package appmgr

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeZip(t *testing.T, names ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "upload.apk")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, n := range names {
		w, _ := z.Create(n)
		w.Write([]byte(n)) // o conteudo e o proprio nome
	}
	z.Close()
	f.Close()
	return p
}

// fakePM responde como o pm e guarda o conteudo de cada parte escrita.
type fakePM struct {
	abi, fail string
	calls     []string
	wrote     []string
}

func (f *fakePM) run(_ context.Context, name string, a ...string) ([]byte, error) {
	c := name + " " + strings.Join(a, " ")
	f.calls = append(f.calls, c)
	switch {
	case strings.HasPrefix(c, "getprop ro.product"):
		return []byte(f.abi + "\n"), nil
	case strings.HasPrefix(c, "getprop"):
		return []byte("240\n"), nil
	case f.fail != "" && strings.Contains(c, f.fail):
		return []byte("Failure [INSTALL_FAILED_X]"), nil
	case strings.HasPrefix(c, "pm install-create"):
		return []byte("Success: created install session [77]"), nil
	case strings.HasPrefix(c, "pm install-write"):
		b, err := os.ReadFile(a[len(a)-1])
		if err != nil {
			return nil, err
		}
		f.wrote = append(f.wrote, string(b))
	}
	return []byte("Success"), nil
}

func TestInstalaSoAsPartesDoAparelho(t *testing.T) {
	apkm := []string{"info.json", "base.apk", "split_config.arm64_v8a.apk", "split_config.armeabi_v7a.apk", "split_config.x86.apk",
		"split_config.mdpi.apk", "split_config.xhdpi.apk", "split_config.xxhdpi.apk", "split_config.pt.apk", "split_extra.apk", "split_extra.config.xxhdpi.apk"}
	for _, tc := range []struct {
		name  string
		files []string
		want  string
	}{
		{"apkm", apkm, "base.apk split_config.armeabi_v7a.apk split_config.xhdpi.apk split_config.pt.apk split_extra.apk split_extra.config.xxhdpi.apk"},
		{"xapk", []string{"manifest.json", "org.x.apk", "config.armeabi_v7a.apk", "config.hdpi.apk", "config.xxhdpi.apk"}, "org.x.apk config.armeabi_v7a.apk config.hdpi.apk"},
	} {
		pm := &fakePM{abi: "armeabi-v7a,armeabi"}
		p := makeZip(t, tc.files...)
		if err := Install(context.Background(), pm.run, p); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := strings.Join(pm.wrote, " "); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
		if last := pm.calls[len(pm.calls)-1]; last != "pm install-commit 77" {
			t.Errorf("%s: %s", tc.name, last)
		}
		if es, _ := os.ReadDir(filepath.Dir(p)); len(es) != 0 {
			t.Errorf("%s: sobraram arquivos: %v", tc.name, es)
		}
	}
}

func TestApkComumContinuaIgual(t *testing.T) {
	pm := &fakePM{}
	p := makeZip(t, "AndroidManifest.xml", "classes.dex", "assets/plugin.apk")
	if err := Install(context.Background(), pm.run, p); err != nil || strings.Join(pm.calls, "|") != "pm install -r "+p {
		t.Fatal(err, pm.calls)
	}
}

func TestPacoteRecusado(t *testing.T) {
	for msg, files := range map[string][]string{
		"processador":   {"base.apk", "split_config.arm64_v8a.apk"},
		"APK principal": {"leia.txt", "split_config.pt.apk"},
		"OBB":           {"org.x.apk", "Android/obb/org.x/main.1.org.x.obb"},
		"bundletool":    {"toc.pb", "splits/base-master.apk"},
	} {
		pm := &fakePM{abi: "armeabi-v7a"}
		if err := Install(context.Background(), pm.run, makeZip(t, files...)); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%s: %v", msg, err)
		}
		if strings.Contains(strings.Join(pm.calls, "|"), "pm ") {
			t.Errorf("%s: chamou o pm: %v", msg, pm.calls)
		}
	}
	bad := filepath.Join(t.TempDir(), "x.apk")
	os.WriteFile(bad, []byte("isto nao e um zip"), 0o600)
	if err := Install(context.Background(), (&fakePM{}).run, bad); err == nil {
		t.Error("aceitou arquivo qualquer")
	}
}

func TestFalhaAbandonaASessao(t *testing.T) {
	for _, step := range []string{"install-write", "install-commit"} {
		pm := &fakePM{abi: "armeabi-v7a", fail: step}
		err := Install(context.Background(), pm.run, makeZip(t, "base.apk", "split_config.pt.apk"))
		if err == nil || pm.calls[len(pm.calls)-1] != "pm install-abandon 77" {
			t.Errorf("%s: %v %v", step, err, pm.calls)
		}
	}
}
