package metrics

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Core e o uso e a frequencia de um nucleo. Nucleo desligado pelo kernel tem Online falso.
type Core struct {
	ID     int     `json:"id"`
	Online bool    `json:"online"`
	Pct    float64 `json:"pct"`
	MHz    int     `json:"mhz"`    // agora; 0 = o kernel nao informa
	MaxMHz int     `json:"maxMhz"` // teto do nucleo
}

// Cores calcula o uso de cada nucleo entre duas leituras.
type Cores struct {
	mu   sync.Mutex
	prev map[int][2]uint64 // nucleo -> total, parado
}

// Sample le <proc>/stat e <sys>/devices/system/cpu. A primeira leitura de um nucleo da 0%.
func (c *Cores) Sample(proc, sys fs.FS) ([]Core, error) {
	raw, err := fs.ReadFile(proc, "stat")
	if err != nil {
		return nil, err
	}
	now := map[int][2]uint64{}
	for l := range strings.Lines(string(raw)) {
		f := strings.Fields(l)
		if len(f) < 5 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		if id, err := strconv.Atoi(f[0][3:]); err == nil { // "cpu" sozinho e a soma
			tot, idle := cpuTimes(f[1:])
			now[id] = [2]uint64{tot, idle}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := []Core{}
	for id := range 16 {
		dir := fmt.Sprintf("devices/system/cpu/cpu%d", id)
		t, online := now[id]
		if !online {
			if _, err := fs.Stat(sys, dir); err != nil {
				break // nao existe: acabaram os nucleos
			}
		}
		k := Core{ID: id, Online: online, MaxMHz: khz(sys, dir+"/cpufreq/cpuinfo_max_freq")}
		if online {
			k.MHz = khz(sys, dir+"/cpufreq/scaling_cur_freq")
			if p, ok := c.prev[id]; ok && t[0] > p[0] && t[1] >= p[1] {
				k.Pct = 100 * float64(t[0]-p[0]-(t[1]-p[1])) / float64(t[0]-p[0])
			}
		}
		out = append(out, k)
	}
	c.prev = now
	return out, nil
}

func khz(sys fs.FS, name string) int {
	b, err := fs.ReadFile(sys, name)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n / 1000
}

// pssTTL: somar o PSS faz o kernel percorrer a memoria toda do processo; o Monitor consulta a cada 5 s.
const pssTTL = 15 * time.Second

// PSS le a memoria proporcional dos processos, lembrando cada leitura por pssTTL.
type PSS struct {
	mu sync.Mutex
	m  map[int]pssRead
}

type pssRead struct {
	name string
	at   time.Time
	mb   float64
}

// Fill preenche PSSMB (0 = o kernel nao informa) e ordena do maior para o menor.
func (p *PSS) Fill(fsys fs.FS, l []Proc, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	next := map[int]pssRead{}
	for i := range l {
		r, ok := p.m[l[i].PID]
		if !ok || r.name != l[i].Name || now.Sub(r.at) >= pssTTL {
			r = pssRead{l[i].Name, now, readPSS(fsys, l[i].PID)}
		}
		next[l[i].PID], l[i].PSSMB = r, r.mb
	}
	p.m = next
	slices.SortStableFunc(l, func(a, b Proc) int {
		x, y := cmpMB(a), cmpMB(b)
		switch {
		case x > y:
			return -1
		case x < y:
			return 1
		}
		return 0
	})
}

func cmpMB(p Proc) float64 {
	if p.PSSMB > 0 {
		return p.PSSMB
	}
	return p.RSSMB
}

func readPSS(fsys fs.FS, pid int) float64 {
	b, err := fs.ReadFile(fsys, strconv.Itoa(pid)+"/smaps_rollup")
	if err != nil {
		return 0
	}
	for l := range strings.Lines(string(b)) {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "Pss:" {
			kb, _ := strconv.ParseFloat(f[1], 64)
			return kb / 1024
		}
	}
	return 0
}
