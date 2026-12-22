package guard

import (
	"context"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

type world struct {
	now     time.Time
	v       settings.Values
	temp    float64
	awake   bool
	idle    time.Duration
	playing bool
	sound   bool
	panel   time.Time
	shown   []Alert
	result  map[string]Result
	slept   int
}

func newWorld() (*world, *Guard) {
	w := &world{now: time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC), v: settings.Defaults(), temp: 60, awake: true, result: map[string]Result{}}
	g := New(Deps{
		Now:      func() time.Time { return w.now },
		Settings: func() settings.Values { return w.v },
		SetDND:   func() { w.v.Thermal.DND = true },
		TempC:    func() (float64, bool) { return w.temp, true },
		Power:    func(context.Context) (Power, error) { return Power{Awake: w.awake, Idle: w.idle, Sound: w.sound}, nil },
		Playing:  func(context.Context) bool { return w.playing },
		Panel:    func() time.Time { return w.panel },
		Show:     func(_ context.Context, a Alert) error { w.shown = append(w.shown, a); return nil },
		Poll: func(_ context.Context, id string) (Result, bool) {
			r, ok := w.result[id]
			return r, ok
		},
		Sleep: func(context.Context) error { w.slept++; w.awake = false; return nil },
	})
	return w, g
}

func (w *world) adv(d time.Duration) { w.now = w.now.Add(d); w.idle += d }

var ctx = context.Background()

func TestInatividadeAvisaEApagaSemResposta(t *testing.T) {
	w, g := newWorld()
	w.idle = 4 * time.Minute
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("avisou cedo demais")
	}
	w.adv(time.Minute)
	g.Tick(ctx)
	if len(w.shown) != 1 || w.shown[0].TTL != 30 {
		t.Fatalf("deveria avisar: %+v", w.shown)
	}
	w.adv(20 * time.Second)
	g.Tick(ctx)
	if w.slept != 0 {
		t.Fatal("apagou antes do prazo")
	}
	w.adv(20 * time.Second)
	g.Tick(ctx)
	if w.slept != 1 {
		t.Fatal("deveria apagar sem resposta")
	}
}

func TestManterAcesaCancela(t *testing.T) {
	w, g := newWorld()
	w.idle = 6 * time.Minute
	g.Tick(ctx)
	w.result[w.shown[0].ID] = Result{Button: 0}
	w.idle = 0 // apertar OK no controle conta como uso
	g.Tick(ctx)
	w.adv(time.Minute)
	g.Tick(ctx)
	if w.slept != 0 || g.Pending() {
		t.Fatal("manter acesa nao funcionou")
	}
}

func TestVideoTocandoEPainelAbertoContamComoUso(t *testing.T) {
	w, g := newWorld()
	w.idle = time.Hour
	w.playing = true
	g.Tick(ctx)
	w.playing = false
	w.panel = w.now.Add(-time.Minute)
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("nao deveria avisar")
	}
	w.v.Idle.KeepIfPanel = false
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("tocou ha pouco: ainda conta como uso")
	}
	w.adv(time.Duration(w.v.Idle.Minutes) * time.Minute)
	g.Tick(ctx)
	if len(w.shown) != 1 {
		t.Fatal("sem o criterio do painel deveria avisar")
	}
}

func TestTermicoNaoPerturbeEReaviso(t *testing.T) {
	w, g := newWorld()
	w.temp = 86
	g.Tick(ctx)
	if len(w.shown) != 1 || w.shown[0].Check == "" {
		t.Fatalf("aviso termico: %+v", w.shown)
	}
	w.result[w.shown[0].ID] = Result{Button: 0}
	g.Tick(ctx)
	w.temp = 87.5
	g.Tick(ctx)
	if len(w.shown) != 1 {
		t.Fatal("+1,5 grau nao deveria reavisar (delta 3)")
	}
	w.temp = 89.1
	g.Tick(ctx)
	if len(w.shown) != 2 {
		t.Fatal("+3 graus deveria reavisar")
	}
	w.result[w.shown[1].ID] = Result{Button: 0, Checked: true}
	g.Tick(ctx)
	w.temp = 99
	g.Tick(ctx)
	if !w.v.Thermal.DND || len(w.shown) != 2 {
		t.Fatal("nao perturbe deveria silenciar")
	}
}

func TestTermicoSemRespostaApagaEEpisodioNovo(t *testing.T) {
	w, g := newWorld()
	w.temp = 90
	g.Tick(ctx)
	w.now = w.now.Add(66 * time.Second)
	g.Tick(ctx)
	if w.slept != 1 {
		t.Fatal("sem resposta em 60 s deveria apagar")
	}
	w.awake = true // usuario acendeu de novo
	w.temp = 70    // esfriou
	g.Tick(ctx)
	w.temp = 86 // aqueceu de novo: novo aviso
	g.Tick(ctx)
	if len(w.shown) != 2 {
		t.Fatalf("novo episodio deveria avisar: %d", len(w.shown))
	}
}

func TestLuzApagadaNaoAcendeParaAvisar(t *testing.T) {
	w, g := newWorld()
	w.awake = false
	w.temp = 95
	w.idle = time.Hour
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("nao deveria acender a luz para avisar")
	}
}

func TestParsePower(t *testing.T) {
	out := "  mWakefulness=Awake\n  mLastUserActivityTime=5399959 (425157 ms ago)\n"
	a, d, ok := ParsePower(out)
	if !a || !ok || d != 425157*time.Millisecond {
		t.Fatal(a, d, ok)
	}
}

func TestTocouHaPoucoNaoAvisa(t *testing.T) {
	w, g := newWorld()
	limit := time.Duration(w.v.Idle.Minutes) * time.Minute
	w.idle = limit - time.Minute
	w.playing = true
	g.Tick(ctx)       // segunda metade da janela: registra que tocou
	w.playing = false // Prime carregando o proximo episodio
	w.adv(2 * time.Minute)
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("tocou dentro da janela: nao deveria avisar")
	}
	w.adv(limit)
	g.Tick(ctx)
	if len(w.shown) != 1 {
		t.Fatal("parado ha mais que a janela: deveria avisar")
	}
}

func TestSomNoComecoDaJanelaContaAteOFim(t *testing.T) {
	w, g := newWorld()
	limit := time.Duration(w.v.Idle.Minutes) * time.Minute
	w.idle = limit / 4
	w.sound = true
	g.Tick(ctx) // primeira metade: so a leitura barata
	w.sound = false
	w.adv(limit * 3 / 4)
	g.Tick(ctx)
	if len(w.shown) != 0 {
		t.Fatal("houve som dentro da janela: nao deveria avisar")
	}
	w.adv(limit / 4)
	g.Tick(ctx)
	if len(w.shown) != 1 {
		t.Fatal("janela inteira em silencio: deveria avisar")
	}
}
