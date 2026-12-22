package telemetry

import (
	"context"
	"io/fs"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/media"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/metrics"
)

var blackFocus = regexp.MustCompile(`mCurrentFocus=.*BlackActivity`)

// Collector le uma amostra do aparelho, com as mesmas fontes do Monitor.
type Collector struct {
	Sys, Proc fs.FS
	Run       func(ctx context.Context, name string, args ...string) ([]byte, error)
	// Who diz quem usou o painel ha pouco (pode ser nil)
	Who func(now time.Time) string
	cpu metrics.CPU // proprio: o do Monitor mede entre as consultas do painel
}

// Prime faz a primeira leitura da CPU: o uso e a diferenca entre duas leituras.
func (c *Collector) Prime() { _, _ = c.cpu.Sample(c.Proc) }

// Collect devolve false enquanto o relogio do projetor nao foi acertado pela rede
// (ele liga com data antiga, e a amostra cairia no dia errado).
func (c *Collector) Collect(ctx context.Context, now time.Time) (Sample, bool) {
	cpu, _ := c.cpu.Sample(c.Proc)
	if now.Year() < 2025 {
		return Sample{}, false
	}
	s := Sample{T: now.Unix(), CPU: uint8(math.Round(cpu))}
	zones, _ := metrics.ReadThermal(c.Sys)
	for _, z := range zones {
		s.Temp = max(s.Temp, float32(math.Round(z.Celsius*10)/10))
	}
	mem, _ := metrics.ReadMem(c.Proc)
	s.RAM, s.Swap = uint16(mem.AvailableMB), uint16(mem.SwapUsedMB)
	pw, _ := c.Run(ctx, "dumpsys", "power")
	if !strings.Contains(string(pw), "mWakefulness=Awake") {
		return s, true
	}
	win, _ := c.Run(ctx, "dumpsys", "window", "displays")
	if blackFocus.Match(win) {
		return s, true // "apagar a luz" deixa a tela preta com o sistema no ar
	}
	s.On = true
	if c.Who != nil {
		s.User = c.Who(now)
	}
	s.App = media.Parse(string(win), "").Package
	ses, _ := c.Run(ctx, "dumpsys", "media_session")
	s.Play = media.Active(string(ses))
	return s, true
}
