package metrics

import (
	"bufio"
	"bytes"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Mem resume /proc/meminfo em megabytes.
type Mem struct {
	TotalMB     int `json:"totalMB"`
	AvailableMB int `json:"availableMB"`
	SwapTotalMB int `json:"swapTotalMB"`
	SwapUsedMB  int `json:"swapUsedMB"`
}

// ReadMem le <fsys>/meminfo (fsys = os.DirFS("/proc") no aparelho).
func ReadMem(fsys fs.FS) (Mem, error) {
	raw, err := fs.ReadFile(fsys, "meminfo")
	if err != nil {
		return Mem{}, err
	}
	kv := map[string]int{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 {
			n, _ := strconv.Atoi(f[1])
			kv[strings.TrimSuffix(f[0], ":")] = n
		}
	}
	return Mem{
		TotalMB:     kv["MemTotal"] / 1024,
		AvailableMB: kv["MemAvailable"] / 1024,
		SwapTotalMB: kv["SwapTotal"] / 1024,
		SwapUsedMB:  (kv["SwapTotal"] - kv["SwapFree"]) / 1024,
	}, nil
}

// ReadUptime devolve os segundos desde o boot (<fsys>/uptime).
func ReadUptime(fsys fs.FS) (float64, error) {
	raw, err := fs.ReadFile(fsys, "uptime")
	if err != nil {
		return 0, err
	}
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		return 0, fs.ErrInvalid
	}
	return strconv.ParseFloat(f[0], 64)
}

// CPU calcula o uso entre duas leituras de <fsys>/stat.
type CPU struct {
	mu         sync.Mutex
	idle, tot  uint64
	havePrev   bool
}

// Sample devolve o uso total (0-100) desde a leitura anterior.
// A primeira chamada devolve 0 (ainda nao ha intervalo).
func (c *CPU) Sample(fsys fs.FS) (float64, error) {
	raw, err := fs.ReadFile(fsys, "stat")
	if err != nil {
		return 0, err
	}
	line, _, _ := strings.Cut(string(raw), "\n")
	f := strings.Fields(line)
	if len(f) < 5 || f[0] != "cpu" {
		return 0, fs.ErrInvalid
	}
	tot, idle := cpuTimes(f[1:])
	c.mu.Lock()
	defer c.mu.Unlock()
	var pct float64
	if c.havePrev && tot > c.tot {
		dt, di := tot-c.tot, idle-c.idle
		pct = 100 * float64(dt-di) / float64(dt)
	}
	c.idle, c.tot, c.havePrev = idle, tot, true
	return pct, nil
}

// cpuTimes soma os tempos de uma linha de /proc/stat (sem o nome).
func cpuTimes(f []string) (tot, idle uint64) {
	for i, s := range f {
		n, _ := strconv.ParseUint(s, 10, 64)
		tot += n
		if i == 3 || i == 4 { // idle + iowait
			idle += n
		}
	}
	return tot, idle
}

// Proc e um processo com seu uso de RAM residente.
type Proc struct {
	PID   int    `json:"pid"`
	Name  string `json:"name"`
	RSSMB float64 `json:"rssMB"`
	// PSSMB: a parte de memoria so dele mais a fatia do que divide com outros (0 = nao medido).
	PSSMB float64 `json:"pssMB,omitempty"`
	// Protected: motivo para nao poder encerrar ("" = pode).
	Protected string `json:"protected,omitempty"`
}

// TopProcs lista os n processos de app (nome com ".") que mais usam RAM.
// Le <fsys>/<pid>/cmdline e <fsys>/<pid>/status. Mais barato que dumpsys meminfo.
func TopProcs(fsys fs.FS, n int) ([]Proc, error) {
	ents, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []Proc
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		cmd, err := fs.ReadFile(fsys, path.Join(e.Name(), "cmdline"))
		if err != nil {
			continue
		}
		name, _, _ := strings.Cut(string(cmd), "\x00")
		if !strings.Contains(name, ".") || strings.HasPrefix(name, "/") {
			continue
		}
		st, err := fs.ReadFile(fsys, path.Join(e.Name(), "status"))
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(st), "\n") {
			if strings.HasPrefix(l, "VmRSS:") {
				f := strings.Fields(l)
				kb, _ := strconv.ParseFloat(f[1], 64)
				out = append(out, Proc{PID: pid, Name: name, RSSMB: kb / 1024})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RSSMB > out[j].RSSMB })
	if len(out) > n {
		out = out[:n]
	}
	return out, nil
}
