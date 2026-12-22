package games

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"
)

// Batalha naval. Cada um posiciona a frota no proprio celular; o projetor e o juiz e
// so revela um navio depois de afundado.
//
// Modos:
//   - duelo: 1x1 classico, tiros alternados (os dois primeiros da sala jogam, o resto assiste);
//   - todos: todos contra todos num poligono de N lados (N = jogadores, 3 a 8). Cada um tem
//     um setor (um trapezio entre a borda e o miolo do poligono), que logicamente e uma grade
//     retangular W x H. Em cada rodada todos miram ao mesmo tempo; os tiros saem juntos.

const (
	nvPlace  = 120 * time.Second // para posicionar; quem nao terminar ganha frota aleatoria
	nvTodosW = 6                 // setor do todos contra todos: colunas ao longo da borda
	nvTodosH = 4                 // linhas, da borda (0) para o miolo
	nvInner  = 0.34              // raio do miolo do poligono (borda = 1)
	nvMaxAll = 8
)

var nvSizes = map[string]struct {
	n     int
	fleet []int
}{
	"rapido":   {6, []int{3, 2, 2}},
	"medio":    {8, []int{4, 3, 2, 2}},
	"classico": {10, []int{5, 4, 3, 3, 2}},
}

type nvOptions struct {
	Mode    string `json:"mode"`    // duelo | todos
	Size    string `json:"size"`    // so no duelo: rapido | medio | classico
	Seconds int    `json:"seconds"` // por vez (duelo) ou por rodada (todos)
}

// nvShip e um navio: proa em (X,Y), deitado (V=false) ou em pe.
type nvShip struct {
	X   int  `json:"x"`
	Y   int  `json:"y"`
	Len int  `json:"len"`
	V   bool `json:"v,omitempty"`
}

func (s nvShip) cells() [][2]int {
	out := make([][2]int, s.Len)
	for i := range out {
		if s.V {
			out[i] = [2]int{s.X, s.Y + i}
		} else {
			out[i] = [2]int{s.X + i, s.Y}
		}
	}
	return out
}

type nvBoard struct {
	ships []nvShip
	shot  []bool // por casa (y*w+x)
	ready bool
	out   bool // perdeu a frota ou saiu
}

type nvAim struct {
	T string `json:"t"` // dono do setor alvo
	X int    `json:"x"`
	Y int    `json:"y"`
}

type nvShot struct {
	By  string `json:"by"`
	T   string `json:"t"`
	X   int    `json:"x"`
	Y   int    `json:"y"`
	Res string `json:"res"` // agua | fogo | afundou
}

type naval struct {
	opt    nvOptions
	w, h   int
	fleet  []int
	phase  string   // place | battle
	order  []string // quem joga, na ordem dos setores
	boards map[string]*nvBoard
	turn   string // duelo: de quem e a vez
	round  int
	aims   map[string]nvAim // todos: miras da rodada
	last   []nvShot         // tiros da ultima vez/rodada
}

func navalDef() Def {
	return Def{ID: "naval", Name: "Batalha naval", Min: 2,
		About: "Esconda a frota no celular e afunde a dos outros. Duelo 1x1 ou todos contra todos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := nvOptions{Mode: "duelo", Size: "medio", Seconds: 30}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			g := &naval{opt: o}
			switch o.Mode {
			case "duelo":
				s, ok := nvSizes[o.Size]
				if !ok {
					return nil, errors.New("tamanho desconhecido")
				}
				g.w, g.h, g.fleet = s.n, s.n, s.fleet
			case "todos":
				g.w, g.h, g.fleet = nvTodosW, nvTodosH, []int{3, 2, 2}
			default:
				return nil, errors.New("modo desconhecido")
			}
			g.opt.Seconds = min(max(o.Seconds, 10), 90)
			return g, nil
		}}
}

// Check confere o numero de jogadores antes de comecar.
func (g *naval) Check(n int) error {
	if g.opt.Mode == "todos" && (n < 3 || n > nvMaxAll) {
		return errors.New("todos contra todos é de 3 a 8 jogadores")
	}
	return nil
}

func (g *naval) Start(r *Room) {
	ps := r.Players()
	if g.opt.Mode == "duelo" {
		ps = ps[:2]
	}
	g.boards = map[string]*nvBoard{}
	for _, p := range ps {
		g.order = append(g.order, p.ID)
		g.boards[p.ID] = &nvBoard{shot: make([]bool, g.w*g.h)}
	}
	g.phase = "place"
	r.Timer(nvPlace)
}

// ---- regras da grade ----

func (g *naval) in(x, y int) bool { return x >= 0 && y >= 0 && x < g.w && y < g.h }

// checkFleet: a frota certa, dentro da grade e sem navio em cima de navio (encostar pode).
func (g *naval) checkFleet(ships []nvShip) error {
	lens := make([]int, len(ships))
	for i, s := range ships {
		lens[i] = s.Len
	}
	want := slices.Clone(g.fleet)
	slices.Sort(lens)
	slices.Sort(want)
	if !slices.Equal(lens, want) {
		return errors.New("a frota não confere")
	}
	used := make([]bool, g.w*g.h)
	for _, s := range ships {
		for _, c := range s.cells() {
			if !g.in(c[0], c[1]) {
				return errors.New("tem navio fora do mapa")
			}
			if used[c[1]*g.w+c[0]] {
				return errors.New("tem navio em cima de outro")
			}
			used[c[1]*g.w+c[0]] = true
		}
	}
	return nil
}

func (g *naval) randomFleet() []nvShip {
	for {
		var out []nvShip
		ok := true
		for _, n := range g.fleet {
			placed := false
			for range 100 {
				s := nvShip{Len: n, V: pick(2) == 1}
				if s.V {
					s.X, s.Y = pick(g.w), pick(g.h-n+1)
				} else {
					s.X, s.Y = pick(g.w-n+1), pick(g.h)
				}
				if g.overlapFree(out, s) {
					out = append(out, s)
					placed = true
					break
				}
			}
			if !placed {
				ok = false
				break
			}
		}
		if ok {
			return out
		}
	}
}

func (g *naval) overlapFree(ships []nvShip, s nvShip) bool {
	for _, c := range s.cells() {
		if !g.in(c[0], c[1]) || g.shipAt(ships, c[0], c[1]) >= 0 {
			return false
		}
	}
	return true
}

func (g *naval) shipAt(ships []nvShip, x, y int) int {
	return slices.IndexFunc(ships, func(s nvShip) bool { return slices.Contains(s.cells(), [2]int{x, y}) })
}

func (g *naval) sunk(b *nvBoard, i int) bool {
	return !slices.ContainsFunc(b.ships[i].cells(), func(c [2]int) bool { return !b.shot[c[1]*g.w+c[0]] })
}

func (g *naval) afloat(b *nvBoard) int {
	n := 0
	for i := range b.ships {
		if !g.sunk(b, i) {
			n++
		}
	}
	return n
}

// fire dispara de by em (t,x,y) e soma os pontos: 1 por acerto, mais 2 por afundar.
func (g *naval) fire(r *Room, by string, a nvAim) nvShot {
	b := g.boards[a.T]
	shot := nvShot{By: by, T: a.T, X: a.X, Y: a.Y, Res: "agua"}
	already := b.shot[a.Y*g.w+a.X]
	b.shot[a.Y*g.w+a.X] = true
	if i := g.shipAt(b.ships, a.X, a.Y); i >= 0 {
		shot.Res = "fogo"
		pts := 1
		if g.sunk(b, i) {
			shot.Res, pts = "afundou", 3
		}
		if !already {
			if p := g.player(r, by); p != nil {
				p.Score += pts
			}
		}
	}
	return shot
}

func (g *naval) player(r *Room, id string) *Player {
	if i := slices.IndexFunc(r.Players(), func(p *Player) bool { return p.ID == id }); i >= 0 {
		return r.Players()[i]
	}
	return nil
}

func (g *naval) alive() []string {
	return slices.DeleteFunc(slices.Clone(g.order), func(id string) bool { return g.boards[id].out })
}

// ---- andamento ----

func (g *naval) battle(r *Room) {
	for _, id := range g.order {
		if b := g.boards[id]; !b.ready && !b.out {
			b.ships, b.ready = g.randomFleet(), true
		}
	}
	g.phase, g.round = "battle", 1
	if g.ended(r, nil) {
		return
	}
	g.aims = map[string]nvAim{}
	if g.opt.Mode == "duelo" {
		g.turn = g.alive()[0]
	}
	g.clock(r)
}

func (g *naval) clock(r *Room) { r.Timer(time.Duration(g.opt.Seconds) * time.Second) }

func (g *naval) placed() bool {
	return !slices.ContainsFunc(g.order, func(id string) bool { b := g.boards[id]; return !b.ready && !b.out })
}

// ended: com um (ou nenhum) de pe, acaba. lastOut = quem caiu junto na ultima rodada (empate).
func (g *naval) ended(r *Room, lastOut []string) bool {
	alive := g.alive()
	if len(alive) > 1 {
		return false
	}
	if len(alive) == 0 {
		alive = lastOut
	}
	best := 0
	for _, p := range r.Players() {
		if !slices.Contains(alive, p.ID) {
			best = max(best, p.Score)
		}
	}
	top := 0
	for _, id := range alive {
		if p := g.player(r, id); p != nil {
			top = max(top, p.Score+5, best+1)
		}
	}
	for _, id := range alive {
		if p := g.player(r, id); p != nil {
			p.Score = top // o vencedor sempre fica na frente do placar
		}
	}
	g.turn, g.aims = "", nil
	r.Finish()
	return true
}

func (g *naval) Timeout(r *Room) {
	switch {
	case g.phase == "place":
		g.battle(r)
	case g.opt.Mode == "duelo": // perdeu a vez
		g.last = nil
		g.pass(r)
	default:
		g.resolve(r)
	}
}

func (g *naval) pass(r *Room) {
	alive := g.alive()
	i := slices.Index(alive, g.turn)
	g.turn = alive[(i+1)%len(alive)]
	g.round++
	g.clock(r)
}

// resolve dispara todas as miras da rodada ao mesmo tempo.
func (g *naval) resolve(r *Room) {
	g.last = nil
	before := g.alive()
	for _, id := range g.order {
		if a, ok := g.aims[id]; ok && !g.boards[id].out {
			g.last = append(g.last, g.fire(r, id, a))
		}
	}
	var fell []string
	for _, id := range before {
		if b := g.boards[id]; g.afloat(b) == 0 {
			b.out = true
			fell = append(fell, id)
		}
	}
	g.aims = map[string]nvAim{}
	if g.ended(r, fell) {
		return
	}
	g.round++
	g.clock(r)
}

func (g *naval) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	b := g.boards[p.ID]
	if b == nil {
		return errors.New("você está só assistindo esta partida")
	}
	if b.out {
		return errors.New("sua frota já afundou")
	}
	switch kind {
	case "place":
		if g.phase != "place" {
			return errors.New("a batalha já começou")
		}
		var ships []nvShip
		if json.Unmarshal(data, &ships) != nil {
			return errors.New("frota inválida")
		}
		if err := g.checkFleet(ships); err != nil {
			return err
		}
		b.ships, b.ready = ships, true
		if g.placed() {
			g.battle(r)
		}
	case "shoot":
		if g.phase != "battle" {
			return errors.New("espere todos posicionarem a frota")
		}
		var a nvAim
		if json.Unmarshal(data, &a) != nil {
			return errors.New("tiro inválido")
		}
		t := g.boards[a.T]
		switch {
		case t == nil || a.T == p.ID:
			return errors.New("escolha um inimigo")
		case t.out:
			return errors.New("essa frota já afundou")
		case !g.in(a.X, a.Y):
			return errors.New("tiro fora do mapa")
		case t.shot[a.Y*g.w+a.X]:
			return errors.New("você já atirou aí")
		}
		if g.opt.Mode == "duelo" {
			if g.turn != p.ID {
				return errors.New("não é a sua vez")
			}
			g.last = []nvShot{g.fire(r, p.ID, a)}
			if t.out = g.afloat(t) == 0; t.out && g.ended(r, nil) {
				return nil
			}
			g.pass(r)
			return nil
		}
		g.aims[p.ID] = a
		if !slices.ContainsFunc(g.alive(), func(id string) bool { _, ok := g.aims[id]; return !ok }) {
			g.resolve(r)
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *naval) Left(r *Room, p *Player) {
	b := g.boards[p.ID]
	if b == nil || b.out {
		return
	}
	b.out = true
	if g.ended(r, nil) {
		return
	}
	switch {
	case g.phase == "place":
		if g.placed() {
			g.battle(r)
		}
	case g.opt.Mode == "duelo":
		if g.turn == p.ID {
			g.turn = g.alive()[0]
			g.clock(r)
		}
	default:
		delete(g.aims, p.ID)
		if !slices.ContainsFunc(g.alive(), func(id string) bool { _, ok := g.aims[id]; return !ok }) {
			g.resolve(r)
		}
	}
}

// ---- geometria do poligono (todos contra todos) ----

// sectors devolve, para cada lado do poligono regular de n lados (raio 1, centro 0,0,
// y para baixo como no SVG), os cantos do setor: [borda a, borda b, miolo b, miolo a].
// A casa (x,y) do setor e a interpolacao bilinear desses cantos (y=0 na borda).
func sectors(n int) [][4][2]float64 {
	v := func(k int, rad float64) [2]float64 {
		a := -math.Pi/2 + (float64(k)-0.5)*2*math.Pi/float64(n)
		return [2]float64{round4(rad * math.Cos(a)), round4(rad * math.Sin(a))}
	}
	out := make([][4][2]float64, n)
	for k := range out {
		out[k] = [4][2]float64{v(k, 1), v(k+1, 1), v(k+1, nvInner), v(k, nvInner)}
	}
	return out
}

func round4(f float64) float64 { return math.Round(f*1e4) / 1e4 }

// ---- o que cada um ve ----

type nvBoardView struct {
	ID string `json:"id"`
	// Grid: uma letra por casa, linha a linha. "." nada, "o" agua, "x" fogo, "#" navio afundado.
	Grid    string         `json:"grid"`
	Afloat  int            `json:"afloat"`
	Ready   bool           `json:"ready"`
	Out     bool           `json:"out"`
	Aimed   bool           `json:"aimed,omitempty"`
	Corners *[4][2]float64 `json:"corners,omitempty"`
}

type nvView struct {
	Mode   string        `json:"mode"`
	Phase  string        `json:"phase"`
	W      int           `json:"w"`
	H      int           `json:"h"`
	Fleet  []int         `json:"fleet"`
	Boards []nvBoardView `json:"boards"`
	Turn   string        `json:"turn,omitempty"`
	Round  int           `json:"round"`
	Last   []nvShot      `json:"last,omitempty"`
	Mine   []nvShip      `json:"mine,omitempty"` // so a propria frota
	Aim    *nvAim        `json:"aim,omitempty"`  // so a propria mira
}

func (g *naval) View(_ *Room, p *Player) any {
	v := nvView{Mode: g.opt.Mode, Phase: g.phase, W: g.w, H: g.h, Fleet: g.fleet, Turn: g.turn, Round: g.round, Last: g.last}
	var sec [][4][2]float64
	if g.opt.Mode == "todos" {
		sec = sectors(len(g.order))
	}
	for i, id := range g.order {
		b := g.boards[id]
		grid := make([]byte, g.w*g.h)
		for c := range grid {
			x, y := c%g.w, c/g.w
			switch s := g.shipAt(b.ships, x, y); {
			case !b.shot[c]:
				grid[c] = '.'
			case s < 0:
				grid[c] = 'o'
			case g.sunk(b, s):
				grid[c] = '#'
			default:
				grid[c] = 'x'
			}
		}
		bv := nvBoardView{ID: id, Grid: string(grid), Afloat: len(g.fleet), Ready: b.ready, Out: b.out}
		if g.phase == "battle" || b.out {
			bv.Afloat = g.afloat(b)
		}
		if g.aims != nil {
			_, bv.Aimed = g.aims[id]
		}
		if sec != nil {
			bv.Corners = &sec[i]
		}
		v.Boards = append(v.Boards, bv)
	}
	if p != nil {
		if b := g.boards[p.ID]; b != nil {
			v.Mine = b.ships
			if a, ok := g.aims[p.ID]; ok {
				v.Aim = &a
			}
		}
	}
	return v
}
