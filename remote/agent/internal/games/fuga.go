package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
)

// Fuga pelo Bairro (issue #17, policia e ladrao de tabuleiro): o telao mostra o
// mapa do bairro em grade. Os ladroes andam em segredo pelo celular (1 casa por
// turno) e so aparecem no telao a cada poucos turnos; a policia anda as claras (ate
// 2 casas) tentando cercar e pisar na casa do ladrao. Se algum ladrao escapar ate o
// ultimo turno, os ladroes vencem.

const (
	fgN      = 7
	fgMove   = 30 * time.Second
	fgCatch  = 4 * time.Second // aviso de prisao/revelacao no telao
	fgCopRun = 2
)

// fgWalls sao predios (casas bloqueadas) do mapa.
var fgWalls = [][2]int{{1, 1}, {5, 1}, {3, 3}, {1, 5}, {5, 5}, {3, 0}, {3, 6}}

type fgOptions struct {
	Turns  int `json:"turns"`
	Reveal int `json:"reveal"` // ladroes aparecem a cada N turnos
}

type fgSeen struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Turn int `json:"turn"`
}

type fuga struct {
	opt     fgOptions
	order   []string
	thieves []string
	pos     map[string][2]int
	caught  map[string]string // ladrao -> policial que prendeu
	seen    map[string]fgSeen // ultima posicao revelada de cada ladrao
	moves   map[string][2]int // jogadas do turno (ainda secretas)
	phase   string            // thief | police | news | end
	turn    int
	news    string
	winner  string // policia | ladroes
}

func fugaDef() Def {
	return Def{ID: "fuga", Name: "Fuga pelo Bairro", Min: 2,
		About: "Polícia e ladrão no tabuleiro: o ladrão anda escondido e a polícia tenta cercá-lo.",
		New: func(raw json.RawMessage) (Game, error) {
			o := fgOptions{Turns: 15, Reveal: 3}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Turns, o.Reveal = min(max(o.Turns, 8), 25), min(max(o.Reveal, 2), 5)
			return &fuga{opt: o}, nil
		}}
}

func (g *fuga) Start(r *Room) {
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
	}
	ids := slices.Clone(g.order)
	for i := len(ids) - 1; i > 0; i-- {
		j := pick(i + 1)
		ids[i], ids[j] = ids[j], ids[i]
	}
	k := 1
	if len(ids) >= 5 {
		k = 2
	}
	g.thieves = slices.Clone(ids[:k])
	g.pos, g.caught, g.seen = map[string][2]int{}, map[string]string{}, map[string]fgSeen{}
	corners := [][2]int{{0, 0}, {6, 6}, {6, 0}, {0, 6}, {2, 0}, {4, 6}, {0, 2}, {6, 4}, {0, 4}, {6, 2}, {4, 0}}
	starts := [][2]int{{3, 2}, {3, 4}}
	c := 0
	for _, id := range ids {
		if g.thief(id) {
			g.pos[id] = starts[len(g.seen)]
			g.seen[id] = fgSeen{g.pos[id][0], g.pos[id][1], 0}
		} else {
			g.pos[id] = corners[c%len(corners)]
			c++
		}
	}
	g.next(r)
}

func (g *fuga) thief(id string) bool { return slices.Contains(g.thieves, id) }
func (g *fuga) free(id string) bool  { return g.thief(id) && g.caught[id] == "" }

func (g *fuga) cops() []string {
	return slices.DeleteFunc(slices.Clone(g.order), g.thief)
}

func (g *fuga) runners() []string {
	return slices.DeleteFunc(slices.Clone(g.thieves), func(id string) bool { return !g.free(id) })
}

func fgOpen(c [2]int) bool {
	return c[0] >= 0 && c[1] >= 0 && c[0] < fgN && c[1] < fgN && !slices.Contains(fgWalls, c)
}

// reach diz se da para ir de a ate b em ate n passos (sem atravessar predios).
func fgReach(a, b [2]int, n int) bool {
	if !fgOpen(b) {
		return false
	}
	front, seen := [][2]int{a}, map[[2]int]bool{a: true}
	for step := 0; step <= n; step++ {
		var next [][2]int
		for _, c := range front {
			if c == b {
				return true
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				x := [2]int{c[0] + d[0], c[1] + d[1]}
				if fgOpen(x) && !seen[x] {
					seen[x] = true
					next = append(next, x)
				}
			}
		}
		front = next
	}
	return false
}

func (g *fuga) copAt(c [2]int) bool {
	return slices.ContainsFunc(g.cops(), func(id string) bool { return g.pos[id] == c })
}

func (g *fuga) next(r *Room) {
	g.turn++
	g.phase, g.moves, g.news = "thief", map[string][2]int{}, ""
	r.Timer(fgMove)
}

// thievesMoved aplica os passos (quem nao andou fica onde esta) e chama a policia.
func (g *fuga) thievesMoved(r *Room) {
	for _, id := range g.runners() {
		if m, ok := g.moves[id]; ok {
			g.pos[id] = m
		}
	}
	if g.turn%g.opt.Reveal == 0 {
		for _, id := range g.runners() {
			g.seen[id] = fgSeen{g.pos[id][0], g.pos[id][1], g.turn}
		}
		g.news = "👀 Ladrão avistado! Turno " + strconv.Itoa(g.turn)
	}
	g.phase, g.moves = "police", map[string][2]int{}
	r.Timer(fgMove)
}

func (g *fuga) policeMoved(r *Room) {
	for _, id := range g.cops() {
		if m, ok := g.moves[id]; ok {
			g.pos[id] = m
		}
	}
	var got []string
	for _, t := range g.runners() {
		for _, c := range g.cops() {
			if g.pos[c] == g.pos[t] {
				g.caught[t] = c
				g.seen[t] = fgSeen{g.pos[t][0], g.pos[t][1], g.turn}
				if p := r.byID(c); p != nil {
					p.Score += 3
				}
				got = append(got, t)
				break
			}
		}
	}
	if len(got) > 0 {
		g.news = "🚨 Preso! " + strconv.Itoa(len(got)) + " ladrão(ões) na viatura"
	}
	switch {
	case len(g.runners()) == 0:
		g.end(r, "policia")
	case g.turn >= g.opt.Turns:
		g.end(r, "ladroes")
	case g.news != "":
		g.phase = "news"
		r.Timer(fgCatch)
	default:
		g.next(r)
	}
}

func (g *fuga) end(r *Room, w string) {
	g.winner, g.phase = w, "end"
	for _, p := range r.Players() {
		switch {
		case w == "policia" && !g.thief(p.ID):
			p.Score += 2
		case w == "ladroes" && g.free(p.ID):
			p.Score += 5
		}
	}
	r.Finish()
}

func (g *fuga) Timeout(r *Room) {
	switch g.phase {
	case "thief":
		g.thievesMoved(r)
	case "police":
		g.policeMoved(r)
	case "news":
		g.next(r)
	}
}

func (g *fuga) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if !slices.Contains(g.order, p.ID) {
		return errors.New("você está só assistindo")
	}
	if kind != "move" {
		return errors.New("jogada inválida")
	}
	var c struct{ X, Y int }
	if json.Unmarshal(data, &c) != nil {
		return errors.New("casa inválida")
	}
	to := [2]int{c.X, c.Y}
	switch {
	case g.phase == "thief" && g.free(p.ID):
		if !fgReach(g.pos[p.ID], to, 1) {
			return errors.New("ladrão anda 1 casa (ou fica parado), sem passar por prédio")
		}
		if g.copAt(to) {
			return errors.New("tem polícia nessa esquina!")
		}
		g.moves[p.ID] = to
		if len(g.moves) == len(g.runners()) {
			g.thievesMoved(r)
		}
	case g.phase == "police" && !g.thief(p.ID):
		if !fgReach(g.pos[p.ID], to, fgCopRun) {
			return errors.New("a polícia anda até 2 casas, sem passar por prédio")
		}
		g.moves[p.ID] = to
		if len(g.moves) == len(g.cops()) {
			g.policeMoved(r)
		}
	default:
		return errors.New("espere a sua vez")
	}
	return nil
}

func (g *fuga) Left(r *Room, p *Player) {
	if !slices.Contains(g.order, p.ID) || g.phase == "end" {
		return
	}
	g.order = slices.DeleteFunc(g.order, func(id string) bool { return id == p.ID })
	delete(g.moves, p.ID)
	if g.thief(p.ID) {
		g.thieves = slices.DeleteFunc(g.thieves, func(id string) bool { return id == p.ID })
	}
	switch {
	case len(g.cops()) == 0 || len(g.thieves) == 0:
		r.Finish()
	case len(g.runners()) == 0:
		g.end(r, "policia")
	case g.phase == "thief" && len(g.moves) >= len(g.runners()):
		g.thievesMoved(r)
	case g.phase == "police" && len(g.moves) >= len(g.cops()):
		g.policeMoved(r)
	}
}

type fgPiece struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
}

type fgView struct {
	Phase  string            `json:"phase"`
	Turn   int               `json:"turn"`
	Turns  int               `json:"turns"`
	Reveal int               `json:"reveal"`
	N      int               `json:"n"`
	Walls  [][2]int          `json:"walls"`
	Cops   []fgPiece         `json:"cops"`
	Seen   map[string]fgSeen `json:"seen"`   // ultima vez que cada ladrao foi visto
	Caught map[string]string `json:"caught"` // ladrao -> quem prendeu
	Moved  []string          `json:"moved,omitempty"`
	News   string            `json:"news,omitempty"`
	Winner string            `json:"winner,omitempty"`
	Hidden []fgPiece         `json:"hidden,omitempty"` // posicoes reais: so no fim
	// so no celular
	Role string    `json:"role,omitempty"` // ladrao | policia
	Me   *fgPiece  `json:"me,omitempty"`
	Pals []fgPiece `json:"pals,omitempty"` // outros ladroes (ladrao ve os comparsas)
	Mine *fgPiece  `json:"mine,omitempty"` // jogada deste turno
}

func (g *fuga) View(_ *Room, p *Player) any {
	v := fgView{Phase: g.phase, Turn: g.turn, Turns: g.opt.Turns, Reveal: g.opt.Reveal, N: fgN, Walls: fgWalls,
		Seen: g.seen, Caught: g.caught, News: g.news, Winner: g.winner}
	for _, id := range g.cops() {
		v.Cops = append(v.Cops, fgPiece{id, g.pos[id][0], g.pos[id][1]})
	}
	for _, id := range g.order {
		if _, ok := g.moves[id]; ok {
			v.Moved = append(v.Moved, id)
		}
	}
	if g.phase == "end" {
		for _, id := range g.thieves {
			v.Hidden = append(v.Hidden, fgPiece{id, g.pos[id][0], g.pos[id][1]})
		}
	}
	if p == nil || !slices.Contains(g.order, p.ID) {
		return v
	}
	v.Role = "policia"
	if g.thief(p.ID) {
		v.Role = "ladrao"
		for _, id := range g.thieves {
			if id != p.ID {
				v.Pals = append(v.Pals, fgPiece{id, g.pos[id][0], g.pos[id][1]})
			}
		}
	}
	v.Me = &fgPiece{p.ID, g.pos[p.ID][0], g.pos[p.ID][1]}
	if m, ok := g.moves[p.ID]; ok {
		v.Mine = &fgPiece{p.ID, m[0], m[1]}
	}
	return v
}
