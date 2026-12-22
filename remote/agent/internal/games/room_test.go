package games

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
)

// clock e um relogio de mentira que dispara os temporizadores ao avancar.
type clock struct {
	t    time.Time
	jobs []*job
}
type job struct {
	at time.Time
	f  func()
}

func (c *clock) after(d time.Duration, f func()) func() {
	j := &job{c.t.Add(d), f}
	c.jobs = append(c.jobs, j)
	return func() { c.jobs = slices.DeleteFunc(c.jobs, func(x *job) bool { return x == j }) }
}

func (c *clock) advance(d time.Duration) {
	end := c.t.Add(d)
	for {
		var next *job
		for _, j := range c.jobs {
			if !j.at.After(end) && (next == nil || j.at.Before(next.at)) {
				next = j
			}
		}
		if next == nil {
			break
		}
		c.t = next.at
		c.jobs = slices.DeleteFunc(c.jobs, func(x *job) bool { return x == next })
		next.f()
	}
	c.t = end
}

// fake: quem manda "ponto" pontua; acaba quando o tempo (10 s) termina.
type fake struct{ left int }

func (g *fake) Start(r *Room) { r.Timer(10 * time.Second) }
func (g *fake) Act(r *Room, p *Player, kind string, _ json.RawMessage) error {
	if kind != "ponto" {
		return errors.New("jogada inválida")
	}
	p.Score++
	return nil
}
func (g *fake) Timeout(r *Room)     { r.Finish() }
func (g *fake) Left(*Room, *Player) { g.left++ }
func (g *fake) View(_ *Room, p *Player) any {
	if p == nil {
		return "telao"
	}
	return "segredo de " + p.Name
}

func setup(t *testing.T, path string, defs ...Def) (*Manager, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)}
	if defs == nil {
		defs = []Def{{ID: "fake", Name: "Teste", Min: 2, New: func(json.RawMessage) (Game, error) { return &fake{}, nil }}}
	}
	m := New(path, func() time.Time { return c.t }, defs)
	m.after = c.after
	return m, c
}

// phone e um celular (ou telao, com p nil) ligado na sala.
type phone struct {
	r *Room
	p *Player
	c *hub.Peer
}

func connect(t *testing.T, r *Room, p *Player) *phone {
	t.Helper()
	x := &phone{r, p, hub.NewPeer()}
	if !r.Attach(p, x.c) {
		t.Fatal("nao conectou")
	}
	return x
}

func (x *phone) send(msg string) { x.r.Handle(x.p, x.c, []byte(msg)) }

func (x *phone) act(kind string, data any) {
	b, _ := json.Marshal(map[string]any{"type": "act", "kind": kind, "data": data})
	x.send(string(b))
}

// last devolve o ultimo estado recebido e os erros desde a chamada anterior.
func (x *phone) last() (s snapshot, errs []string) {
	for _, b := range x.c.Drain() {
		var m struct{ Type, Text string }
		json.Unmarshal(b, &m)
		switch m.Type {
		case "room":
			s = snapshot{}
			json.Unmarshal(b, &s)
		case "error":
			errs = append(errs, m.Text)
		case "closed":
			s = snapshot{Type: "closed"}
		}
	}
	return
}

func guest(t *testing.T, r *Room, nick string) *phone {
	t.Helper()
	tok, err := r.JoinGuest(nick)
	if err != nil {
		t.Fatal(err)
	}
	return connect(t, r, r.Guest(tok))
}

func TestSalaDoComecoAoFim(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games.json")
	m, c := setup(t, path)
	r, _ := m.Create("ana")
	if again, _ := m.Create("ana"); again != r {
		t.Fatal("ana deveria voltar para a sala dela")
	}
	pa, _ := r.JoinUser("ana")
	ana, tv := connect(t, r, pa), connect(t, r, nil)
	ana.send(`{"type":"start","game":"fake"}`)
	if _, errs := ana.last(); len(errs) != 1 || !strings.Contains(errs[0], "2 jogadores") {
		t.Fatalf("deveria exigir 2 jogadores: %v", errs)
	}
	bia := guest(t, r, "  Vó   Bia ")
	bia.send(`{"type":"start","game":"fake"}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("convidado nao comeca a partida")
	}
	ana.send(`{"type":"start","game":"fake"}`)
	bia.act("ponto", nil)
	bia.act("ponto", nil)
	ana.act("ponto", nil)
	bia.act("trapaça", nil)
	s, errs := bia.last()
	if len(errs) != 1 || s.View != "segredo de Vó Bia" || s.Players[1].Score != 2 || s.Deadline-s.Now != 10000 {
		t.Fatalf("got %+v %v", s, errs)
	}
	if s, errs := tv.last(); s.View != "telao" || s.You != "" || len(errs) != 0 {
		t.Fatalf("telao: %+v %v", s, errs)
	}
	c.advance(10 * time.Second)
	s, _ = tv.last()
	if s.Phase != over || len(s.Winners) != 1 || s.Winners[0] != bia.p.ID || s.Deadline != 0 {
		t.Fatalf("fim: %+v", s)
	}
	bia.act("ponto", nil) // atrasada: nao conta mais
	if bia.p.Score != 2 {
		t.Fatal("pontuou depois do fim")
	}
	// placar sobrevive a reinicio do agente
	top := loadScores(path).Top(8)
	if len(top) != 2 || top[0].Name != "Vó Bia" || top[0].Wins != 1 || top[0].Points != 2 || top[1].Matches != 1 || top[1].Wins != 0 {
		t.Fatalf("ranking: %+v", top)
	}
	ana.send(`{"type":"start","game":"fake"}`)
	if s, _ := ana.last(); s.Phase != playing || s.Players[1].Score != 0 {
		t.Fatalf("revanche deveria zerar os pontos: %+v", s)
	}
}

func TestApelidosELotacao(t *testing.T) {
	m, _ := setup(t, "")
	r, _ := m.Create("ana")
	for _, n := range []string{"", "   ", "<script>", strings.Repeat("a", 17), "-x"} {
		if _, err := r.JoinGuest(n); err != ErrBadNick {
			t.Errorf("%q: %v", n, err)
		}
	}
	if _, err := r.JoinGuest("ANA"); err != ErrNickTaken {
		t.Fatalf("apelido repetido: %v", err)
	}
	for i := range MaxPlayers - 1 {
		if _, err := r.JoinGuest("conv " + strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.JoinGuest("mais um"); err != ErrFull {
		t.Fatalf("lotada: %v", err)
	}
	if _, err := r.JoinUser("bia"); err != ErrFull {
		t.Fatalf("lotada: %v", err)
	}
	if _, err := r.JoinUser("ana"); err != nil {
		t.Fatal("quem ja esta dentro sempre volta")
	}
}

func TestAnfitriaoSaiRemoveEEncerra(t *testing.T) {
	m, _ := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana := connect(t, r, pa)
	zeca := guest(t, r, "zeca")
	pb, _ := r.JoinUser("bia")
	bia := connect(t, r, pb)
	bia.send(`{"type":"kick","id":"` + zeca.p.ID + `"}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("so o anfitriao remove")
	}
	ana.send(`{"type":"leave"}`)
	if s, _ := ana.last(); s.Type != "closed" {
		t.Fatal("ana deveria ter saido")
	}
	if s, _ := bia.last(); s.Host != bia.p.ID || !s.Control {
		t.Fatalf("a sala deveria passar para quem tem conta: %+v", s)
	}
	bia.send(`{"type":"kick","id":"` + zeca.p.ID + `"}`)
	if s, _ := zeca.last(); s.Type != "closed" || r.Alive(zeca.p) || r.Attach(zeca.p, hub.NewPeer()) {
		t.Fatal("zeca deveria ter sido removido")
	}
	bia.send(`{"type":"end"}`)
	if _, err := m.Room(r.Code); err != ErrNoRoom {
		t.Fatal("sala deveria ter fechado")
	}
}

func TestAnfitriaoOfflineCedeOControle(t *testing.T) {
	m, _ := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana := connect(t, r, pa)
	pb, _ := r.JoinUser("bia")
	bia := connect(t, r, pb)
	r.Detach(pa, ana.c)
	if s, _ := bia.last(); !s.Control || s.Players[0].Online {
		t.Fatalf("bia deveria poder assumir: %+v", s)
	}
}

func TestSairNoMeioAvisaOJogo(t *testing.T) {
	g := &fake{}
	m, _ := setup(t, "", Def{ID: "fake", Min: 2, New: func(json.RawMessage) (Game, error) { return g, nil }})
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana, bia := connect(t, r, pa), guest(t, r, "bia")
	ana.send(`{"type":"start","game":"fake"}`)
	bia.send(`{"type":"leave"}`)
	if g.left != 1 {
		t.Fatal("o jogo nao soube da saida")
	}
}

func TestSalaVaziaFechaSozinha(t *testing.T) {
	m, c := setup(t, "")
	r, _ := m.Create("ana") // ninguem chegou a conectar
	pa, _ := r.JoinUser("ana")
	c.advance(9 * time.Minute)
	ana := connect(t, r, pa)
	c.advance(time.Hour)
	if _, err := m.Room(r.Code); err != nil {
		t.Fatal("com gente dentro nao fecha")
	}
	r.Detach(pa, ana.c)
	c.advance(emptyFor)
	if len(m.List()) != 0 || len(c.jobs) != 0 {
		t.Fatalf("deveria ter fechado sem deixar relogio: %v %d", m.List(), len(c.jobs))
	}
}

func TestLimites(t *testing.T) {
	m, c := setup(t, "")
	r, _ := m.Create("u0")
	for i := 1; i < maxRooms; i++ {
		if _, err := m.Create("u" + strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.Create("outro"); err != ErrTooMany {
		t.Fatalf("salas demais: %v", err)
	}
	p, _ := r.JoinUser("u0")
	a, b := connect(t, r, p), guest(t, r, "bia")
	a.send(`{"type":"start","game":"fake"}`)
	for range 40 {
		b.act("ponto", nil)
	}
	if b.p.Score != msgsPerSecond {
		t.Fatalf("limite por segundo: %d", b.p.Score)
	}
	c.advance(time.Second)
	b.act("ponto", nil)
	if b.p.Score != msgsPerSecond+1 {
		t.Fatal("deveria voltar depois de 1 s")
	}
}

func TestPlacarCorrompidoNaoEApagado(t *testing.T) {
	path := filepath.Join(t.TempDir(), "games.json")
	os.WriteFile(path, []byte("{quebrado"), 0o600)
	s := loadScores(path)
	s.Add(time.Now(), []Result{{Name: "ana", Points: 1, Won: true}})
	if b, _ := os.ReadFile(path + ".corrompido"); string(b) != "{quebrado" {
		t.Fatal("perdeu o arquivo antigo")
	}
	if loadScores(path).Top(1)[0].Name != "ana" {
		t.Fatal("nao gravou o novo")
	}
}

func TestPlacarLimitaConvidados(t *testing.T) {
	s := loadScores("")
	t0 := time.Now()
	s.Add(t0, []Result{{Name: "ana", Points: 1}})
	for i := range maxRanked + 5 {
		s.Add(t0.Add(time.Duration(i+1)*time.Second), []Result{{Name: "g" + strconv.Itoa(i), Guest: true, Points: 2}})
	}
	top := s.Top(1000)
	if len(top) != maxRanked || !slices.ContainsFunc(top, func(r Rank) bool { return r.Name == "ana" }) || slices.ContainsFunc(top, func(r Rank) bool { return r.Name == "g0" }) {
		t.Fatalf("sobraram %d", len(top))
	}
}

// A sequencia de vitorias e por sala e atravessa jogos; o ranking da noite e por jogo.
func TestSequenciaRankingDaNoiteEJogarDeNovo(t *testing.T) {
	newFake := func(json.RawMessage) (Game, error) { return &fake{}, nil }
	m, c := setup(t, "", Def{ID: "fake", Name: "Teste", Min: 2, New: newFake}, Def{ID: "outro", Name: "Outro", Min: 2, New: newFake})
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	r.SetPicture(pa, "https://lh3.googleusercontent.com/a")
	ana, bia, tv := connect(t, r, pa), guest(t, r, "Bia"), connect(t, r, nil)
	play := func(game string, winner *phone) snapshot {
		ana.send(`{"type":"start","game":"` + game + `"}`)
		winner.act("ponto", nil)
		c.advance(10 * time.Second)
		s, _ := tv.last()
		return s
	}
	play("fake", ana)
	s := play("outro", ana) // outro jogo: a sequencia continua
	if s.Players[0].Streak != 2 || s.Players[1].Streak != 0 || s.Players[0].Picture == "" {
		t.Fatalf("sequencia: %+v", s.Players)
	}
	if len(s.Night) != 2 || s.Night[0].ID != pa.ID || s.Night[0].Wins != 1 || s.Night[0].Points != 1 {
		t.Fatalf("ranking da noite do jogo outro: %+v", s.Night)
	}
	bia.send(`{"type":"again"}`)
	if s, errs := tv.last(); len(errs) != 0 || !s.Players[1].Again {
		t.Fatalf("jogar de novo: %+v %v", s.Players, errs)
	}
	s = play("fake", bia)
	if s.Players[0].Streak != 0 || s.Players[1].Streak != 1 || s.Players[1].Again {
		t.Fatalf("sequencia quebrada: %+v", s.Players)
	}
	if s.Night[0].Wins != 1 || len(s.Night) != 2 {
		t.Fatalf("ranking da noite do fake: %+v", s.Night)
	}
	if r.Streak(bia.p) != 1 {
		t.Fatal("Streak")
	}
}
