// Package stats acumula tempo ligado e tempo de luz acesa por dia.
package stats

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

// Day guarda os segundos acumulados num dia.
type Day struct {
	Date     string `json:"date"`
	OnSec    int64  `json:"onSec"`
	LightSec int64  `json:"lightSec"`
}

// Tracker soma o tempo entre observacoes. Intervalos maiores que maxGap
// (agente parado, aparelho desligado) sao descartados.
type Tracker struct {
	mu     sync.Mutex
	days   map[string]*Day
	last   time.Time
	awake  bool
	path   string
	maxGap time.Duration
	keep   int
}

// New carrega o historico salvo em path.
func New(path string) *Tracker {
	t := &Tracker{days: map[string]*Day{}, path: path, maxGap: 2 * time.Minute, keep: 90}
	if b, err := os.ReadFile(path); err == nil {
		var ds []Day
		if json.Unmarshal(b, &ds) == nil {
			for i := range ds {
				d := ds[i]
				t.days[d.Date] = &d
			}
		}
	}
	return t
}

// Observe registra o estado (luz acesa ou nao) no instante now.
func (t *Tracker) Observe(now time.Time, awake bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.last.IsZero() {
		if gap := now.Sub(t.last); gap > 0 && gap <= t.maxGap {
			t.add(t.last, now, t.awake)
		}
	}
	t.last, t.awake = now, awake
}

// add distribui o intervalo entre os dias (vira a meia-noite corretamente).
func (t *Tracker) add(from, to time.Time, awake bool) {
	for from.Before(to) {
		y, m, d := from.Date()
		next := time.Date(y, m, d+1, 0, 0, 0, 0, from.Location())
		end := to
		if next.Before(end) {
			end = next
		}
		key := from.Format("2006-01-02")
		day := t.days[key]
		if day == nil {
			day = &Day{Date: key}
			t.days[key] = day
		}
		sec := int64(end.Sub(from) / time.Second)
		day.OnSec += sec
		if awake {
			day.LightSec += sec
		}
		from = end
	}
}

// Days devolve os ultimos n dias (mais recente por ultimo).
func (t *Tracker) Days(n int) []Day {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]Day, 0, len(t.days))
	for _, d := range t.days {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out
}

// Save grava o historico, mantendo so os ultimos dias.
func (t *Tracker) Save() error {
	if t.path == "" {
		return nil
	}
	b, _ := json.Marshal(t.Days(t.keep))
	return disk.Write(t.path, b)
}
