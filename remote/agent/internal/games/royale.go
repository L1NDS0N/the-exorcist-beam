package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Batalha naval battle royale: todos contra todos num mar so. Cada um recebe uma frota
// escondida (so aparece no proprio celular; da para sortear de novo enquanto ninguem
// atirou). Em cada rodada todos miram uma casa ao mesmo tempo e os tiros saem juntos:
// acerta o barco de quem estiver la. A tempestade fecha o mar pelas bordas a cada
// rodadas e afunda o que pegar. O ultimo barco de pe vence. Reaproveita nvShip/nvShot.

const (
	ryPlace     = 45 * time.Second // para conferir (ou sortear de novo) a frota
	ryStormFrom = 4                // a tempestade comeca nesta rodada
	ryStormEach = 2                // e fecha um anel a cada N rodadas
	ryElimBonus = 2                // por eliminar alguem
)

var ryFleet = []int{3, 2}

type ryOptions struct {
	Seconds int `json:"seconds"` // por rodada
}

type royale struct {
	opt    ryOptions
	n      int // lado do mar
	phase  string
	order  []string
	ships  map[string][]nvShip
	ready  map[string]bool
	out    map[string]int // id -> rodada em que afundou
	by     map[string]string
	shot   []bool
	aims   map[string][2]int
	round  int
	ring   int // aneis tomados pela tempestade
	last   []nvShot
	storm  []string // quem a tempestade afundou na ultima rodada
	winner []string
}

func royaleDef() Def {
	return Def{ID: "royale", Name: "Naval battle royale", Min: 3,
		About: "Todos contra todos num mar só, com a tempestade fechando. O último barco de pé vence.",
		New: func(raw json.RawMessage) (Game, error) {
			o := ryOptions{Seconds: 20}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds = min(max(o.Seconds, 10), 60)
			return &royale{opt: o}, nil
		}}
}

// ryside: o mar cresce com a sala (3 jogadores = 9x9, 12 = 16x16).
func ryside(players int) int { return min(16, 6+players) }

func (g *royale) Start(r *Room) {
	g.n = ryside(len(r.Players()))
	g.shot = make([]bool, g.n*g.n)
	g.ships, g.ready, g.out, g.by = map[string][]nvShip{}, map[string]bool{}, map[string]int{}, map[string]string{}
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
		g.ships[p.ID] = g.randomFleet(p.ID)
	}
	g.phase = "place"
	r.Timer(ryPlace)
}

func (g *royale) in(x, y int) bool { return x >= 0 && y >= 0 && x < g.n && y < g.n }

// owner diz de quem e o barco na casa (x,y) e o indice dele; "" = agua.
func (g *royale) owner(x, y int) (string, int) {
	for _, id := range g.order {
		for i, s := range g.ships[id] {
			if slices.Contains(s.cells(), [2]int{x, y}) {
				return id, i
			}
		}
	}
	return "", -1
}

// randomFleet sorteia a frota de id sem encostar em ninguem (uma casa de folga).
func (g *royale) randomFleet(id string) []nvShip {
	halo := 1
	free := func(s nvShip, mine []nvShip) bool {
		for _, c := range s.cells() {
			if !g.in(c[0], c[1]) {
				return false
			}
			for dx := -halo; dx <= halo; dx++ {
				for dy := -halo; dy <= halo; dy++ {
					if o, _ := g.owner(c[0]+dx, c[1]+dy); o != "" && o != id {
						return false
					}
				}
			}
			if slices.ContainsFunc(mine, func(m nvShip) bool { return slices.Contains(m.cells(), c) }) {
				return false
			}
		}
		return true
	}
	for try := 0; ; try++ {
		var out []nvShip
		for _, l := range ryFleet {
			for range 200 {
				s := nvShip{Len: l, V: pick(2) == 1}
				if s.V {
					s.X, s.Y = pick(g.n), pick(g.n-l+1)
				} else {
					s.X, s.Y = pick(g.n-l+1), pick(g.n)
				}
				if free(s, out) {
					out = append(out, s)
					break
				}
			}
		}
		if len(out) == len(ryFleet) {
			return out
		}
		if try > 30 { // mar lotado: pode encostar, so nao sobrepor
			halo = 0
		}
	}
}

func (g *royale) sunk(id string, i int) bool {
	return !slices.ContainsFunc(g.ships[id][i].cells(), func(c [2]int) bool { return !g.shot[c[1]*g.n+c[0]] })
}

func (g *royale) afloat(id string) int {
	n := 0
	for i := range g.ships[id] {
		if !g.sunk(id, i) {
			n++
		}
	}
	return n
}

func (g *royale) alive() []string {
	return slices.DeleteFunc(slices.Clone(g.order), func(id string) bool { _, o := g.out[id]; return o })
}

func (g *royale) battle(r *Room) {
	g.phase, g.round, g.aims = "battle", 1, map[string][2]int{}
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *royale) Timeout(r *Room) {
	if g.phase == "place" {
		g.battle(r)
		return
	}
	g.resolve(r)
}

// safe: a casa ainda esta fora da tempestade.
func (g *royale) safe(x, y int) bool {
	return x >= g.ring && y >= g.ring && x < g.n-g.ring && y < g.n-g.ring
}

func (g *royale) resolve(r *Room) {
	g.last, g.storm = nil, nil
	before := g.alive()
	// os tiros saem juntos: primeiro marca, depois conta
	type hit struct {
		by string
		x  int
		y  int
	}
	var hits []hit
	for _, id := range g.order {
		if a, ok := g.aims[id]; ok && slices.Contains(before, id) {
			hits = append(hits, hit{id, a[0], a[1]})
		}
	}
	fresh := map[int]bool{}
	for _, h := range hits {
		if c := h.y*g.n + h.x; !g.shot[c] {
			fresh[c], g.shot[c] = true, true
		}
	}
	for _, h := range hits {
		s := nvShot{By: h.by, X: h.x, Y: h.y, Res: "agua"}
		if o, i := g.owner(h.x, h.y); o != "" {
			s.T, s.Res = o, "fogo"
			pts := 1
			if g.sunk(o, i) {
				s.Res, pts = "afundou", 3
			}
			if fresh[h.y*g.n+h.x] && o != h.by {
				if p := r.byID(h.by); p != nil {
					p.Score += pts
				}
				delete(fresh, h.y*g.n+h.x) // dois no mesmo lugar: so o primeiro pontua
			}
		}
		g.last = append(g.last, s)
	}
	// quem afundou pelos tiros
	for _, id := range before {
		if g.afloat(id) == 0 {
			g.out[id] = g.round
			for _, h := range hits {
				if o, _ := g.owner(h.x, h.y); o == id && h.by != id {
					g.by[id] = h.by
				}
			}
			if p := r.byID(g.by[id]); p != nil {
				p.Score += ryElimBonus
			}
		}
	}
	// a tempestade fecha um anel e afunda o que pegar
	if g.round >= ryStormFrom && (g.round-ryStormFrom)%ryStormEach == 0 && g.ring < g.n/2-1 {
		g.ring++
		for c := range g.shot {
			if !g.safe(c%g.n, c/g.n) {
				g.shot[c] = true
			}
		}
		for _, id := range g.alive() {
			if g.afloat(id) == 0 {
				g.out[id] = g.round
				g.storm = append(g.storm, id)
			}
		}
	}
	g.aims = map[string][2]int{}
	if g.ended(r, before) {
		return
	}
	g.round++
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

// ended: com um (ou nenhum) de pe, acaba. Se todos cairam juntos, empatam os da rodada.
func (g *royale) ended(r *Room, before []string) bool {
	alive := g.alive()
	if len(alive) > 1 {
		return false
	}
	if len(alive) == 0 {
		alive = slices.DeleteFunc(slices.Clone(before), func(id string) bool { return g.out[id] != g.round })
	}
	best := 0
	for _, p := range r.Players() {
		if !slices.Contains(alive, p.ID) {
			best = max(best, p.Score)
		}
	}
	top := 0
	for _, id := range alive {
		if p := r.byID(id); p != nil {
			top = max(top, p.Score+5, best+1)
		}
	}
	for _, id := range alive {
		if p := r.byID(id); p != nil {
			p.Score = top
		}
	}
	g.winner, g.aims, g.phase = alive, nil, "end"
	r.Finish()
	return true
}

func (g *royale) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if _, ok := g.ships[p.ID]; !ok {
		return errors.New("você está só assistindo esta partida")
	}
	if _, o := g.out[p.ID]; o {
		return errors.New("sua frota já afundou; assista ao fim")
	}
	switch kind {
	case "shuffle":
		if g.phase != "place" {
			return errors.New("a batalha já começou")
		}
		g.ships[p.ID] = nil
		g.ships[p.ID] = g.randomFleet(p.ID)
		return nil
	case "ready":
		if g.phase != "place" {
			return nil
		}
		g.ready[p.ID] = true
		if len(g.ready) == len(g.order) {
			g.battle(r)
		}
		return nil
	case "shoot":
	default:
		return errors.New("jogada inválida")
	}
	if g.phase != "battle" {
		return errors.New("espere a batalha começar")
	}
	var a struct{ X, Y int }
	if json.Unmarshal(data, &a) != nil || !g.in(a.X, a.Y) {
		return errors.New("tiro fora do mapa")
	}
	if !g.safe(a.X, a.Y) {
		return errors.New("aí já é tempestade")
	}
	if g.shot[a.Y*g.n+a.X] {
		return errors.New("já atiraram aí")
	}
	if o, _ := g.owner(a.X, a.Y); o == p.ID {
		return errors.New("aí é o seu barco!")
	}
	g.aims[p.ID] = [2]int{a.X, a.Y}
	if !slices.ContainsFunc(g.alive(), func(id string) bool { _, ok := g.aims[id]; return !ok }) {
		g.resolve(r)
	}
	return nil
}

func (g *royale) Left(r *Room, p *Player) {
	if _, ok := g.ships[p.ID]; !ok {
		return
	}
	if _, o := g.out[p.ID]; o {
		return
	}
	g.out[p.ID] = g.round
	delete(g.ready, p.ID)
	delete(g.aims, p.ID)
	if g.ended(r, nil) {
		return
	}
	switch {
	case g.phase == "place" && len(g.ready) == len(g.alive()):
		g.battle(r)
	case g.phase == "battle" && !slices.ContainsFunc(g.alive(), func(id string) bool { _, ok := g.aims[id]; return !ok }):
		g.resolve(r)
	}
}

type ryFleetView struct {
	ID     string `json:"id"`
	Afloat int    `json:"afloat"`
	Out    bool   `json:"out,omitempty"`
	By     string `json:"by,omitempty"` // quem afundou ("" = tempestade/saiu)
	Aimed  bool   `json:"aimed,omitempty"`
	Ready  bool   `json:"ready,omitempty"`
}

type ryView struct {
	Phase string `json:"phase"`
	N     int    `json:"n"`
	Ring  int    `json:"ring"`
	// Grid: uma letra por casa. "." nada, "o" agua, "x" fogo, "#" afundado, "~" tempestade.
	Grid   string        `json:"grid"`
	Round  int           `json:"round"`
	Next   int           `json:"next"` // rodada em que a tempestade fecha de novo
	Fleets []ryFleetView `json:"fleets"`
	Last   []nvShot      `json:"last,omitempty"`
	Storm  []string      `json:"storm,omitempty"`
	Winner []string      `json:"winner,omitempty"`
	Mine   []nvShip      `json:"mine,omitempty"`
	Aim    *[2]int       `json:"aim,omitempty"`
}

func (g *royale) View(_ *Room, p *Player) any {
	v := ryView{Phase: g.phase, N: g.n, Ring: g.ring, Round: g.round, Last: g.last, Storm: g.storm, Winner: g.winner}
	if g.round < ryStormFrom {
		v.Next = ryStormFrom
	} else {
		v.Next = g.round + ryStormEach - (g.round-ryStormFrom)%ryStormEach
	}
	grid := make([]byte, g.n*g.n)
	for c := range grid {
		x, y := c%g.n, c/g.n
		o, i := g.owner(x, y)
		switch {
		case !g.shot[c]:
			grid[c] = '.'
		case o != "" && g.sunk(o, i):
			grid[c] = '#'
		case o != "":
			grid[c] = 'x'
		case !g.safe(x, y):
			grid[c] = '~'
		default:
			grid[c] = 'o'
		}
	}
	v.Grid = string(grid)
	for _, id := range g.order {
		_, out := g.out[id]
		_, aimed := g.aims[id]
		v.Fleets = append(v.Fleets, ryFleetView{id, g.afloat(id), out, g.by[id], aimed, g.ready[id]})
	}
	if p != nil {
		v.Mine = g.ships[p.ID]
		if a, ok := g.aims[p.ID]; ok {
			v.Aim = &a
		}
	}
	return v
}
