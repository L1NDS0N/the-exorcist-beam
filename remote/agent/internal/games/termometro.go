package games

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

// Termometro (issue #108): o telao mostra uma regua entre dois extremos (Frio <->
// Quente). Na vez de alguem, so o celular dele ve um ponto secreto (0 a 100) e ele da
// uma dica em palavras (sem numeros). Os outros arrastam o marcador no celular (cada
// um o seu, ou um marcador so da sala no modo equipe) e travam. Na revelacao:
// 4/3/2 pontos por proximidade; quem deu a dica leva a media da sala.

const (
	tmReveal   = 9 * time.Second
	tmMaxPairs = 60
)

// tmPairs: reguas embutidas para quando o navegador nao manda as de data/termometro.
var tmPairs = [][2]string{
	{"Frio", "Quente"}, {"Inofensivo", "Perigoso"}, {"Nojento", "Delicioso"}, {"Coisa de criança", "Coisa de idoso"},
	{"Barato", "Caro"}, {"Feio", "Bonito"}, {"Chato", "Divertido"}, {"Fácil", "Difícil"}, {"Fraco", "Forte"},
	{"Silencioso", "Barulhento"}, {"Pequeno", "Enorme"}, {"Lento", "Rápido"}, {"Triste", "Alegre"},
	{"Antigo", "Moderno"}, {"Saudável", "Gorduroso"}, {"Calmo", "Estressante"}, {"Comum", "Raro"},
	{"Leve", "Pesado"}, {"Macio", "Duro"}, {"Doce", "Salgado"}, {"Inútil", "Indispensável"},
	{"Cheiroso", "Fedorento"}, {"Fofo", "Assustador"}, {"Brega", "Chique"}, {"Ruim de filme", "Filmão"},
	{"Coisa de pobre", "Coisa de rico"}, {"Mole", "Crocante"}, {"Seguro", "Arriscado"}, {"Infantil", "Adulto"},
	{"Superestimado", "Subestimado"},
}

type tmPair struct {
	A string `json:"a"`
	B string `json:"b"`
}

type tmOptions struct {
	Laps    int      `json:"laps"`    // voltas: cada um da a dica uma vez por volta
	Seconds int      `json:"seconds"` // tempo para marcar
	Team    bool     `json:"team"`    // um marcador so, da sala inteira (bom para celular revezando)
	Pairs   []tmPair `json:"pairs"`   // reguas sorteadas pelo navegador (data/termometro ou IA)
}

type termometro struct {
	opt    tmOptions
	pairs  []tmPair
	order  []string // ordem de quem da a dica
	turn   int      // indice em order
	phase  string   // clue | guess | reveal
	pair   tmPair
	target int
	clue   string
	marks  map[string]int
	locked map[string]bool
	gained map[string]int
	swaps  int // trocas de regua da vez
}

func termometroDef() Def {
	return Def{ID: "termometro", Name: "Termômetro", Min: 2,
		About: "Uma régua entre dois extremos, uma dica e um ponto secreto: quem chega mais perto?",
		New: func(raw json.RawMessage) (Game, error) {
			o := tmOptions{Laps: 1, Seconds: 45}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Laps, o.Seconds = min(max(o.Laps, 1), 3), min(max(o.Seconds, 15), 120)
			g := &termometro{opt: o}
			for _, p := range o.Pairs {
				a, b := tidy(p.A, 28), tidy(p.B, 28)
				if a != "" && b != "" && len(g.pairs) < tmMaxPairs {
					g.pairs = append(g.pairs, tmPair{a, b})
				}
			}
			if len(g.pairs) == 0 {
				for _, p := range tmPairs {
					g.pairs = append(g.pairs, tmPair{p[0], p[1]})
				}
			}
			g.opt.Pairs = nil
			return g, nil
		}}
}

func (g *termometro) Start(r *Room) {
	for range g.opt.Laps {
		for _, p := range r.Players() {
			g.order = append(g.order, p.ID)
		}
	}
	g.turn = -1
	g.next(r)
}

func (g *termometro) giver() string { return g.order[g.turn] }

func (g *termometro) drawPair() {
	i := pick(len(g.pairs))
	g.pair = g.pairs[i]
	if len(g.pairs) > 1 { // sem repetir na partida enquanto houver
		g.pairs = append(g.pairs[:i:i], g.pairs[i+1:]...)
	}
	g.target = 3 + pick(95)
}

// next passa a vez para o proximo que ainda esta na sala; acabou a lista, acabou o jogo.
func (g *termometro) next(r *Room) {
	for {
		g.turn++
		if g.turn >= len(g.order) {
			r.Finish()
			return
		}
		if r.byID(g.giver()) != nil {
			break
		}
	}
	g.phase, g.clue, g.swaps = "clue", "", 0
	g.marks, g.locked, g.gained = map[string]int{}, map[string]bool{}, nil
	g.drawPair()
	r.Timer(90 * time.Second)
}

func (g *termometro) guessers(r *Room) []*Player {
	var out []*Player
	for _, p := range r.Players() {
		if p.ID != g.giver() {
			out = append(out, p)
		}
	}
	return out
}

func tmPoints(d int) int {
	switch {
	case d <= 5:
		return 4
	case d <= 10:
		return 3
	case d <= 16:
		return 2
	}
	return 0
}

func (g *termometro) reveal(r *Room) {
	g.phase, g.gained = "reveal", map[string]int{}
	sum, n := 0, 0
	team, has := g.marks[""]
	for _, p := range g.guessers(r) {
		m, ok := g.marks[p.ID]
		if g.opt.Team {
			m, ok = team, has
		}
		pts := 0
		if ok {
			pts = tmPoints(int(math.Abs(float64(m - g.target))))
		}
		g.gained[p.ID] = pts
		p.Score += pts
		sum += pts
		n++
	}
	if n > 0 {
		if gv := r.byID(g.giver()); gv != nil {
			pts := int(math.Round(float64(sum) / float64(n)))
			g.gained[gv.ID] = pts
			gv.Score += pts
		}
	}
	r.Timer(tmReveal)
}

func (g *termometro) Timeout(r *Room) {
	switch g.phase {
	case "clue": // sem dica: passa a vez
		g.next(r)
	case "guess":
		g.reveal(r)
	default:
		g.next(r)
	}
}

func (g *termometro) allLocked(r *Room) bool {
	if g.opt.Team {
		return g.locked[""]
	}
	for _, p := range g.guessers(r) {
		if !g.locked[p.ID] {
			return false
		}
	}
	return true
}

func (g *termometro) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	isGiver := p.ID == g.giver()
	switch kind {
	case "swap": // troca a regua (ate 2 vezes por vez)
		if g.phase != "clue" || !isGiver && !r.controls(p) {
			return nil
		}
		if g.swaps >= 2 {
			return errors.New("já trocou de régua duas vezes")
		}
		g.swaps++
		g.drawPair()
	case "clue":
		if g.phase != "clue" || !isGiver {
			return nil
		}
		var s string
		_ = json.Unmarshal(data, &s)
		s = tidy(s, 60)
		if s == "" {
			return errors.New("escreva uma dica")
		}
		if strings.ContainsAny(s, "0123456789%") {
			return errors.New("sem números na dica!")
		}
		g.clue, g.phase = s, "guess"
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "mark", "lock":
		if g.phase != "guess" || isGiver {
			return nil
		}
		key := p.ID
		if g.opt.Team {
			key = ""
		}
		if kind == "lock" {
			if _, ok := g.marks[key]; !ok {
				g.marks[key] = 50
			}
			g.locked[key] = true
			if g.allLocked(r) {
				g.reveal(r)
			}
			return nil
		}
		var v float64
		if json.Unmarshal(data, &v) != nil {
			return errors.New("posição inválida")
		}
		if g.locked[key] && !g.opt.Team {
			return errors.New("você já travou")
		}
		g.marks[key] = min(max(int(math.Round(v)), 0), 100)
	case "next": // anfitriao pula a revelacao ou a vez
		if !r.controls(p) {
			return errHostOnly
		}
		switch g.phase {
		case "guess":
			g.reveal(r)
		default:
			g.next(r)
		}
	}
	return nil
}

func (g *termometro) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if p.ID == g.giver() && g.phase != "reveal" {
		g.next(r)
		return
	}
	if g.phase == "guess" && g.allLocked(r) {
		g.reveal(r)
	}
}

type tmView struct {
	Phase  string          `json:"phase"`
	Round  int             `json:"round"`
	Rounds int             `json:"rounds"`
	Giver  string          `json:"giver"`
	A      string          `json:"a"`
	B      string          `json:"b"`
	Clue   string          `json:"clue,omitempty"`
	Team   bool            `json:"team"`
	Target *int            `json:"target,omitempty"`
	Marks  map[string]int  `json:"marks,omitempty"`
	Mine   *int            `json:"mine,omitempty"`
	Locked map[string]bool `json:"locked"`
	Gained map[string]int  `json:"gained,omitempty"`
	Swaps  int             `json:"swaps"`
}

func (g *termometro) View(_ *Room, p *Player) any {
	v := tmView{Phase: g.phase, Round: g.turn + 1, Rounds: len(g.order), Giver: g.giver(), A: g.pair.A, B: g.pair.B,
		Clue: g.clue, Team: g.opt.Team, Locked: g.locked, Gained: g.gained, Swaps: g.swaps}
	if g.phase == "reveal" || p != nil && p.ID == g.giver() {
		t := g.target
		v.Target = &t
	}
	switch {
	case g.phase == "reveal" || g.opt.Team: // equipe: o marcador da sala e de todos
		v.Marks = g.marks
	case p != nil:
		if m, ok := g.marks[p.ID]; ok {
			v.Mine = &m
		}
	}
	return v
}
