package metrics

import (
	"testing"
	"testing/fstest"
	"time"
)

func TestCores(t *testing.T) {
	sys := fstest.MapFS{
		"devices/system/cpu/cpu0/cpufreq/scaling_cur_freq": {Data: []byte("1200000\n")},
		"devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq": {Data: []byte("1512000\n")},
		"devices/system/cpu/cpu1/online":                   {Data: []byte("0")},
		"devices/system/cpu/cpufreq/x":                     {},
	}
	var c Cores
	at := func(s string) []Core {
		l, err := c.Sample(fstest.MapFS{"stat": {Data: []byte(s)}}, sys)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := at("cpu 9 9 9 9 0\ncpu0 100 0 100 800 0\nintr 1\n")
	if len(l) != 2 || !l[0].Online || l[0].Pct != 0 || l[0].MHz != 1200 || l[0].MaxMHz != 1512 || l[1].Online {
		t.Fatalf("primeira leitura: %+v", l)
	}
	l = at("cpu0 150 0 150 900 0\ncpu1 10 0 10 80 0\n") // cpu0: 200 no total, 100 parado
	if l[0].Pct != 50 || !l[1].Online || l[1].Pct != 0 {
		t.Fatalf("segunda leitura: %+v", l)
	}
}

func TestPSS(t *testing.T) {
	fsys := fstest.MapFS{
		"10/smaps_rollup": {Data: []byte("12c00000-ffff ---p 0 00:00 0 [rollup]\nRss: 204800 kB\nPss:              51200 kB\n")},
		"20/smaps_rollup": {Data: []byte("Pss: 102400 kB\n")},
	}
	var p PSS
	now := time.Unix(1000, 0)
	list := func() []Proc {
		return []Proc{{PID: 10, Name: "a.b", RSSMB: 200}, {PID: 20, Name: "c.d", RSSMB: 150}, {PID: 30, Name: "e.f", RSSMB: 70}}
	}
	l := list()
	p.Fill(fsys, l, now)
	if l[0].PID != 20 || l[0].PSSMB != 100 || l[1].PID != 30 || l[1].PSSMB != 0 || l[2].PSSMB != 50 {
		t.Fatalf("ordem por PSS (sem PSS vale o RSS): %+v", l)
	}
	fsys["10/smaps_rollup"].Data = []byte("Pss: 1024 kB\n")
	l = list()
	if p.Fill(fsys, l, now.Add(5*time.Second)); l[2].PSSMB != 50 {
		t.Fatalf("deveria reaproveitar a leitura: %+v", l)
	}
	l = list()
	if p.Fill(fsys, l, now.Add(20*time.Second)); l[2].PSSMB != 1 {
		t.Fatalf("deveria ler de novo: %+v", l)
	}
}
