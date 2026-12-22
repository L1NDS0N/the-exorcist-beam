// Package guard protege a luz de projecao (issue #13): apaga por inatividade e
// avisa na tela quando o aparelho esquenta demais. Roda so se alguma protecao
// estiver ligada; cada ciclo custa uma leitura de sysfs e um `dumpsys power`.
package guard

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

// StyleToast: aviso so informativo, pequeno no canto, some sozinho. O resto (decisoes) fica modal.
const StyleToast = "toast"

// Alert e uma tela de aviso mostrada pelo APK.
type Alert struct {
	ID      string
	Title   string
	Message string
	Buttons []string // o primeiro recebe o foco
	Check   string   // texto da caixa de selecao (vazio = sem caixa)
	TTL     int      // segundos ate a acao padrao
	Square  bool     // imagem quadrada sem recorte (QR)
	NoFocus bool     // nao rouba o foco do app em primeiro plano
	Anim    string   // arquivo de imagem animada (WebP/GIF) mostrada grande (#57)
	Sound   string   // URL de um som curto tocado junto (#57)
	Big     bool     // texto da mensagem grande (#57)
	From    string   // quem enviou (#57)
	Style   string   // StyleToast = aviso discreto no canto, sem foco nem toque; vazio = janela (modal)
}

// Result e a resposta do usuario na tela.
type Result struct {
	Button  int  `json:"button"` // indice; -1 = tempo esgotado
	Checked bool `json:"checked"`
}

// Deps sao as conexoes com o aparelho (injetaveis para testes).
type Deps struct {
	Now      func() time.Time
	Settings func() settings.Values
	SetDND   func()
	TempC    func() (float64, bool) // maior temperatura
	Power    func(ctx context.Context) (Power, error)
	Playing  func(ctx context.Context) bool // video/audio tocando (conferencia completa, mais cara)
	Panel    func() time.Time               // ultimo acesso ao painel web
	Show     func(ctx context.Context, a Alert) error
	Poll     func(ctx context.Context, id string) (Result, bool)
	Sleep    func(ctx context.Context) error // apagar a luz
	Log      func(format string, a ...any)
}

// Power e o que uma leitura de `dumpsys power` diz a cada ciclo.
type Power struct {
	Awake bool
	Idle  time.Duration // desde o ultimo toque
	Sound bool          // som saindo do aparelho
}

type pending struct {
	alert Alert
	kind  string // "thermal" | "idle"
	shown time.Time
	tempC float64
}

type Guard struct {
	d         Deps
	p         *pending
	seq       int
	lastTempC float64   // temperatura do ultimo aviso termico (0 = fora do episodio)
	lastAlert time.Time // hora do ultimo aviso termico
	lastPlay  time.Time // ultima vez em que algo estava tocando
}

func New(d Deps) *Guard {
	if d.Log == nil {
		d.Log = func(string, ...any) {}
	}
	return &Guard{d: d}
}

// Active diz se vale a pena rodar o laco.
func Active(v settings.Values) bool { return v.Idle.Enabled || v.Thermal.Enabled }

// Tick e chamado periodicamente (a cada ~15 s; mais rapido enquanto ha aviso na tela).
func (g *Guard) Tick(ctx context.Context) {
	v := g.d.Settings()
	now := g.d.Now()
	if g.p != nil {
		g.checkPending(ctx, now)
		return
	}
	pw, err := g.d.Power(ctx)
	if err != nil || !pw.Awake {
		return // luz apagada: ja esta descansando, nada a fazer (e nao acende para avisar)
	}
	if v.Thermal.Enabled && g.thermal(ctx, v.Thermal, now) {
		return
	}
	if v.Idle.Enabled {
		g.idle(ctx, v.Idle, now, pw)
	}
}

// Pending diz se ha aviso na tela (o laco pode verificar mais vezes).
func (g *Guard) Pending() bool { return g.p != nil }

func (g *Guard) checkPending(ctx context.Context, now time.Time) {
	p := g.p
	if r, ok := g.d.Poll(ctx, p.alert.ID); ok {
		g.p = nil
		if r.Button >= 0 {
			if p.kind == "thermal" && r.Checked {
				g.d.SetDND()
				g.d.Log("protecao: aviso termico silenciado (nao perturbe)")
			}
			return
		}
	} else if now.Sub(p.shown) < time.Duration(p.alert.TTL+5)*time.Second {
		return // ainda na tela
	}
	g.p = nil
	g.d.Log("protecao: sem resposta ao aviso %q; apagando a luz", p.kind)
	_ = g.d.Sleep(ctx)
}

func (g *Guard) thermal(ctx context.Context, t settings.Thermal, now time.Time) bool {
	c, ok := g.d.TempC()
	if !ok {
		return false
	}
	if c < t.LimitC-3 {
		g.lastTempC = 0 // esfriou: o proximo aquecimento e um novo episodio
		return false
	}
	if c < t.LimitC || t.DND {
		return false
	}
	again := g.lastTempC == 0 ||
		(t.ReAlertDeltaC > 0 && c >= g.lastTempC+t.ReAlertDeltaC) ||
		(t.ReAlertMinutes > 0 && now.Sub(g.lastAlert) >= time.Duration(t.ReAlertMinutes)*time.Minute)
	if !again {
		return false
	}
	g.lastTempC, g.lastAlert = c, now
	g.show(ctx, "thermal", Alert{
		Title: "Seu projetor está superaquecendo",
		Message: fmt.Sprintf("Ele chegou a %d °C. Tá na hora de dar uma paradinha!\n"+
			"Deixe o ambiente mais ventilado e o aparelho longe de paredes e cobertores.\n"+
			"Sem resposta, a luz apaga em %d s para esfriar.", int(math.Round(c)), t.NoReplySeconds),
		Buttons: []string{"OK"},
		Check:   "Não perturbe novamente",
		TTL:     t.NoReplySeconds,
	}, now, c)
	return true
}

func (g *Guard) idle(ctx context.Context, s settings.Idle, now time.Time, pw Power) {
	idle := pw.Idle
	limit := time.Duration(s.Minutes) * time.Minute
	if s.KeepIfPanel {
		if p := g.d.Panel(); !p.IsZero() && now.Sub(p) < idle {
			idle = now.Sub(p)
		}
	}
	if s.KeepIfPlaying {
		// O som vem de graca na leitura de cada ciclo, entao vale para a janela inteira. A conferencia
		// completa so roda na segunda metade: assim lembramos que algo tocou mesmo se, na hora de
		// avisar, o app estiver carregando ou entre um episodio e outro.
		if pw.Sound || (idle >= limit/2 && g.d.Playing(ctx)) {
			g.lastPlay = now
		}
		if !g.lastPlay.IsZero() && now.Sub(g.lastPlay) < limit {
			return
		}
	}
	if idle < limit {
		return
	}
	g.show(ctx, "idle", Alert{
		Title:   "Ninguém está usando o projetor?",
		Message: fmt.Sprintf("A luz vai apagar em %d s para poupar o aparelho.\nAperte OK no controle para manter acesa.", s.WarnSeconds),
		Buttons: []string{"Manter acesa"},
		TTL:     s.WarnSeconds,
	}, now, 0)
}

func (g *Guard) show(ctx context.Context, kind string, a Alert, now time.Time, c float64) {
	g.seq++
	a.ID = kind + strconv.Itoa(g.seq) + strconv.FormatInt(now.Unix(), 36)
	if err := g.d.Show(ctx, a); err != nil {
		g.d.Log("protecao: nao deu para mostrar o aviso (%v); apagando a luz", err)
		if kind == "thermal" {
			_ = g.d.Sleep(ctx) // sem tela de aviso, protege o aparelho mesmo assim
		}
		return
	}
	g.d.Log("protecao: aviso %q na tela", kind)
	g.p = &pending{alert: a, kind: kind, shown: now, tempC: c}
}

var reIdle = regexp.MustCompile(`mLastUserActivityTime=\d+ \((\d+) ms ago\)`)

// ParsePower le `dumpsys power`: luz acesa e tempo desde o ultimo toque.
func ParsePower(out string) (awake bool, idle time.Duration, ok bool) {
	awake = regexp.MustCompile(`mWakefulness=Awake`).MatchString(out)
	m := reIdle.FindStringSubmatch(out)
	if m == nil {
		return awake, 0, false
	}
	ms, _ := strconv.ParseInt(m[1], 10, 64)
	return awake, time.Duration(ms) * time.Millisecond, true
}
