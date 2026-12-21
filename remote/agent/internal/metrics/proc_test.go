package metrics

import (
	"testing"
	"testing/fstest"
)

func TestReadMem(t *testing.T) {
	fsys := fstest.MapFS{"meminfo": {Data: []byte("MemTotal:  1015808 kB\nMemFree: 1 kB\nMemAvailable:  543744 kB\nSwapTotal: 762368 kB\nSwapFree: 560640 kB\n")}}
	m, err := ReadMem(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := Mem{TotalMB: 992, AvailableMB: 531, SwapTotalMB: 744, SwapUsedMB: 197}
	if m != want {
		t.Fatalf("got %+v want %+v", m, want)
	}
}

func TestReadUptime(t *testing.T) {
	u, err := ReadUptime(fstest.MapFS{"uptime": {Data: []byte("8040.55 30000.10\n")}})
	if err != nil || u != 8040.55 {
		t.Fatalf("got %v %v", u, err)
	}
}

func TestCPUSample(t *testing.T) {
	var c CPU
	a := fstest.MapFS{"stat": {Data: []byte("cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 1 1 1 1\n")}}
	b := fstest.MapFS{"stat": {Data: []byte("cpu  150 0 150 900 0 0 0 0 0 0\n")}}
	if p, _ := c.Sample(a); p != 0 {
		t.Fatalf("primeira leitura deveria ser 0, got %v", p)
	}
	p, err := c.Sample(b) // delta: tot 200, idle 100 -> 50%
	if err != nil || p != 50 {
		t.Fatalf("got %v %v, want 50", p, err)
	}
}

func TestTopProcs(t *testing.T) {
	fsys := fstest.MapFS{
		"100/cmdline": {Data: []byte("io.github.aedev.flow\x00")},
		"100/status":  {Data: []byte("Name: flow\nVmRSS:\t  165888 kB\n")},
		"200/cmdline": {Data: []byte("com.spocky.projengmenu\x00")},
		"200/status":  {Data: []byte("VmRSS:\t  141312 kB\n")},
		"300/cmdline": {Data: []byte("/system/bin/surfaceflinger\x00")}, // nativo: ignorado
		"300/status":  {Data: []byte("VmRSS:\t  99999 kB\n")},
		"self/status": {Data: []byte("VmRSS: 1 kB\n")}, // nao numerico: ignorado
	}
	got, err := TopProcs(fsys, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "io.github.aedev.flow" || got[0].RSSMB != 162 || got[1].PID != 200 {
		t.Fatalf("got %+v", got)
	}
}
