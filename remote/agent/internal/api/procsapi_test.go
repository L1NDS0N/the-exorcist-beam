package api

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestProtectReason(t *testing.T) {
	deny := []string{"init", "zygote", "zygote64", "system_server", "surfaceflinger", "servicemanager",
		"vold", "logd", "lmkd", "adbd", "netd", "/system/bin/hy300d", "io.hy300.painel", "io.hy300.painel:alert",
		"com.android.systemui", "com.android.launcher3", "com.hy.launcher", "/system/bin/surfaceflinger", ""}
	for _, n := range deny {
		if protectReason(500, n, 10, 9) == "" {
			t.Errorf("%q deveria ser protegido", n)
		}
	}
	if protectReason(1, "qualquer", 10, 9) == "" || protectReason(10, "x.y", 10, 9) == "" || protectReason(9, "sh", 10, 9) == "" {
		t.Error("pid 1, agente e pai devem ser protegidos")
	}
	for _, n := range []string{"com.netflix.ninja", "org.videolan.vlc:remote", "toybox"} {
		if r := protectReason(500, n, 10, 9); r != "" {
			t.Errorf("%q nao deveria ser protegido: %s", n, r)
		}
	}
}

func TestKillProc(t *testing.T) {
	s, f, _ := newTest(t)
	s.KillWait = time.Millisecond
	p := s.Proc.(fstest.MapFS)
	p["700/cmdline"] = &fstest.MapFile{Data: []byte("org.videolan.vlc:remote\x00")}
	p["701/cmdline"] = &fstest.MapFile{Data: []byte("system_server\x00")}
	p["702/comm"] = &fstest.MapFile{Data: []byte("toybox\n")}
	h := s.Handler()
	if c := do(h, "POST", "/api/admin/procs/701/kill", "").Code; c != 403 {
		t.Fatalf("system_server: %d", c)
	}
	if c := do(h, "POST", "/api/admin/procs/1/kill", "").Code; c != 404 && c != 403 {
		t.Fatalf("pid 1: %d", c)
	}
	if c := do(h, "POST", "/api/admin/procs/x/kill", "").Code; c != 400 {
		t.Fatalf("pid invalido: %d", c)
	}
	if c := anon(h, "POST", "/api/admin/procs/700/kill", "").Code; c == 204 {
		t.Fatal("sem login encerrou")
	}
	if c := do(h, "POST", "/api/admin/procs/700/kill", "").Code; c != 204 {
		t.Fatalf("vlc: %d", c)
	}
	if c := do(h, "POST", "/api/admin/procs/702/kill", "").Code; c != 204 {
		t.Fatalf("toybox: %d", c)
	}
	hist := strings.Join(f.History(), "|")
	if !strings.Contains(hist, "am force-stop org.videolan.vlc") || !strings.Contains(hist, "kill -15 702") || !strings.Contains(hist, "kill -9 702") {
		t.Fatalf("chamadas: %s", hist)
	}
	for _, c := range f.History() {
		if strings.Contains(c, "reboot") || strings.Contains(c, "keyevent") || strings.Contains(c, "svc power") || strings.Contains(c, "701") {
			t.Fatalf("chamada proibida: %s", c)
		}
	}
}
