package input

import (
	"context"
	"io"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
)

// Codigos do kernel usados pelo mouse virtual.
const (
	evRel     = 0x02
	relX      = 0x00
	relY      = 0x01
	relWheel  = 0x08
	btnLeft   = 0x110
	btnRight  = 0x111
	btnMiddle = 0x112
)

// MouseIdle e quanto tempo o mouse virtual fica aberto sem uso.
const MouseIdle = 45 * time.Second

// MouseCmd e um pacote de movimento vindo do painel.
type MouseCmd struct {
	DX, DY float64 // pixels relativos
	Wheel  int     // >0 sobe, <0 desce (entalhes)
	Click  string  // "", "left", "middle"
}

// EncodeMouse monta os input_event de um pacote (sem botoes que voltam/desligam).
func EncodeMouse(dx, dy, wheel int, click uint16) []byte {
	var b []byte
	if dx != 0 {
		b = append(b, event(evRel, relX, int32(dx))...)
	}
	if dy != 0 {
		b = append(b, event(evRel, relY, int32(dy))...)
	}
	if wheel != 0 {
		b = append(b, event(evRel, relWheel, int32(wheel))...)
	}
	if len(b) > 0 {
		b = append(b, event(evSyn, 0, 0)...)
	}
	if click != 0 {
		b = append(b, event(evKey, click, 1)...)
		b = append(b, event(evSyn, 0, 0)...)
		b = append(b, event(evKey, click, 0)...)
		b = append(b, event(evSyn, 0, 0)...)
	}
	return b
}

// Mouse injeta movimento relativo. Usa um mouse virtual (uinput) aberto sob
// demanda, que o Android mostra com a seta propria; fecha apos MouseIdle.
// Sem uinput, simula com `input tap`/`input swipe` numa posicao rastreada.
type Mouse struct {
	Open     func() (io.WriteCloser, error) // nil = sem uinput
	Runner   device.Runner
	W, H     int
	Idle     time.Duration
	mu       sync.Mutex
	dev      io.WriteCloser
	timer    *time.Timer
	x, y     float64
	noUinput bool
}

// Send aplica um pacote.
func (m *Mouse) Send(ctx context.Context, c MouseCmd) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dx, dy := clampDelta(c.DX), clampDelta(c.DY)
	wheel := max(-10, min(10, c.Wheel))
	var btn uint16
	switch c.Click {
	case "left":
		btn = btnLeft
	case "middle":
		btn = btnMiddle
	}
	if m.dev == nil && !m.noUinput && m.Open != nil {
		if d, err := m.Open(); err == nil {
			m.dev = d
		} else {
			m.noUinput = true
		}
	}
	if m.dev != nil {
		m.touch()
		if buf := EncodeMouse(dx, dy, wheel, btn); len(buf) > 0 {
			if _, err := m.dev.Write(buf); err == nil {
				return nil
			}
			m.closeLocked() // reabre no proximo pacote
		}
		return nil
	}
	return m.fallback(ctx, dx, dy, wheel, btn != 0)
}

func (m *Mouse) fallback(ctx context.Context, dx, dy, wheel int, click bool) error {
	if m.W <= 0 || m.H <= 0 {
		return nil
	}
	if m.x == 0 && m.y == 0 {
		m.x, m.y = float64(m.W)/2, float64(m.H)/2
	}
	m.x = math.Max(0, math.Min(float64(m.W-1), m.x+float64(dx)))
	m.y = math.Max(0, math.Min(float64(m.H-1), m.y+float64(dy)))
	px, py := strconv.Itoa(int(m.x)), strconv.Itoa(int(m.y))
	if wheel != 0 {
		y2 := int(math.Max(0, math.Min(float64(m.H-1), m.y+float64(wheel*120))))
		if _, err := m.Runner.Run(ctx, "input", "swipe", px, py, px, strconv.Itoa(y2), "150"); err != nil {
			return err
		}
	}
	if click {
		_, err := m.Runner.Run(ctx, "input", "tap", px, py)
		return err
	}
	return nil
}

func (m *Mouse) touch() {
	idle := m.Idle
	if idle <= 0 {
		idle = MouseIdle
	}
	if m.timer == nil {
		m.timer = time.AfterFunc(idle, m.Close)
	} else {
		m.timer.Reset(idle)
	}
}

// Close fecha o mouse virtual (a seta some do Android).
func (m *Mouse) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closeLocked()
}

func (m *Mouse) closeLocked() {
	if m.dev != nil {
		m.dev.Close()
		m.dev = nil
	}
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
}

// Active diz se o mouse virtual esta aberto.
func (m *Mouse) Active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dev != nil
}

func clampDelta(v float64) int {
	if math.IsNaN(v) {
		return 0
	}
	return int(math.Round(math.Max(-500, math.Min(500, v))))
}
