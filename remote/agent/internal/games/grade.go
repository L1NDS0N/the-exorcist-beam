package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Grade Assombrada: 25 palavras no telao, dois times (lilas x dourado). So os
// mestres veem no celular de quem e cada palavra. O mestre da vez manda uma pista
// "PALAVRA N"; o time vota no celular e a mais votada e revelada. Acertou, segue
// (ate N+1); neutra ou do outro time passa a vez; a maldita perde na hora.
// Vence quem revelar todas as suas primeiro.

const (
	gdCells  = 25
	gdLilas  = 0
	gdOuro   = 1
	gdNeutra = 2
	gdMaldit = 3
	gdDone   = 8 * time.Second // grade aberta no telao antes do resultado
	gdMemo   = "grade.mestres"
)

type gdOptions struct {
	Theme    string   `json:"theme"`
	Level    string   `json:"level"`
	Clue     int      `json:"clue"`     // segundos para a pista; 0 = sem tempo
	Vote     int      `json:"vote"`     // segundos por votacao; 0 = sem tempo
	AIMaster bool     `json:"aiMaster"` // a IA pode ser mestre
	Cards    []webCard `json:"cards,omitempty"`
}

type gdCell struct {
	Word string
	Kind int
	Open bool
}

type gdClue struct {
	Team int    `json:"team"`
	Word string `json:"word"`
	N    int    `json:"n"`
}

type grade struct {
	opt     gdOptions
	pool    []card
	phase   string // teams | clue | guess | done
	teams   [2][]string
	masters [2]string
	cells   [gdCells]gdCell
	first   int
	turn    int
	clue    gdClue
	left    int // palpites que ainda cabem nesta pista
	guessed int
	votes   map[string]int // -1 = passar a vez
	winner  int
	why     string // todas | maldita | saiu
	log     []gdClue
}

func gradeDef() Def {
	return Def{ID: "grade", Name: "Grade Assombrada", Min: 4,
		About: "Dois times, 25 palavras e um mestre que sabe tudo. Pistas de uma palavra; cuidado com a maldita 💀.",
		New: func(raw json.RawMessage) (Game, error) {
			o := gdOptions{Clue: 0, Vote: 60}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Clue != 0 {
				o.Clue = min(max(o.Clue, 30), 300)
			}
			if o.Vote != 0 {
				o.Vote = min(max(o.Vote, 20), 180)
			}
			g := &grade{opt: o, winner: -1}
			if g.pool = webPool(o.Cards, maxWebCards); len(g.pool) < gdCells {
				g.pool = cards(o.Theme, o.Level)
			}
			g.opt.Cards = nil
			// na grade, palavra solta cabe melhor e a pista fica mais justa
			if one := slices.DeleteFunc(slices.Clone(g.pool), func(c card) bool { return strings.ContainsAny(c.Word, " -") }); len(one) >= gdCells {
				g.pool = one
			}
			if len(g.pool) < gdCells {
				g.pool = cards("", "") // tema pequeno demais: completa com tudo
			}
			return g, nil
		}}
}

func (g *grade) Start(r *Room) {
	g.phase = "teams"
	g.shuffleTeams(r)
}

// shuffleTeams sorteia os times (alternando) e escolhe os mestres pelo rodizio da sala.
func (g *grade) shuffleTeams(r *Room) {
	var ids []string
	for _, p := range r.Players() {
		ids = append(ids, p.ID)
	}
	shuffle(ids)
	g.teams = [2][]string{}
	for i, id := range ids {
		g.teams[i%2] = append(g.teams[i%2], id)
	}
	for t := range 2 {
		g.masters[t] = g.pickMaster(r, t)
	}
}

// pickMaster: quem foi mestre ha mais tempo (ou nunca foi). A IA so se permitido.
func (g *grade) pickMaster(r *Room, t int) string {
	memo := r.Memo(gdMemo)
	best, bestAt := "", len(memo)+1
	for _, id := range g.teams[t] {
		p := r.byID(id)
		if p == nil || p.AI && !g.opt.AIMaster && len(g.teams[t]) > 1 {
			continue
		}
		at := slices.Index(memo, id) // -1 = nunca foi
		if best == "" || at < bestAt {
			best, bestAt = id, at
		}
	}
	return best
}

func (g *grade) deal(r *Room) {
	g.first = pick(2)
	kinds := make([]int, 0, gdCells)
	for range 9 {
		kinds = append(kinds, g.first)
	}
	for range 8 {
		kinds = append(kinds, 1-g.first)
	}
	for range 7 {
		kinds = append(kinds, gdNeutra)
	}
	kinds = append(kinds, gdMaldit)
	for i := len(kinds) - 1; i > 0; i-- {
		j := pick(i + 1)
		kinds[i], kinds[j] = kinds[j], kinds[i]
	}
	var used []string
	for i := range g.cells {
		c := r.Draw(g.pool)
		for tries := 0; slices.ContainsFunc(used, func(w string) bool { return sameWord(w, c.Word) || derived(w, c.Word) }) && tries < 20; tries++ {
			c = r.Draw(g.pool)
		}
		used = append(used, c.Word)
		g.cells[i] = gdCell{Word: c.Word, Kind: kinds[i]}
	}
	g.turn = g.first
}

func (g *grade) begin(r *Room) {
	memo := r.Memo(gdMemo)
	for _, m := range g.masters {
		memo = append(slices.DeleteFunc(slices.Clone(memo), func(x string) bool { return x == m }), m)
	}
	r.SetMemo(gdMemo, memo[max(0, len(memo)-24):])
	g.deal(r)
	g.newClue(r)
}

func (g *grade) newClue(r *Room) {
	g.phase, g.clue, g.votes, g.guessed, g.left = "clue", gdClue{Team: g.turn}, nil, 0, 0
	if g.opt.Clue > 0 {
		r.Timer(time.Duration(g.opt.Clue) * time.Second)
	} else {
		r.StopTimer()
	}
}

func (g *grade) voteClock(r *Room) {
	g.votes = map[string]int{}
	if g.opt.Vote > 0 {
		r.Timer(time.Duration(g.opt.Vote) * time.Second)
	} else {
		r.StopTimer()
	}
}

func (g *grade) teamOf(id string) int {
	for t := range 2 {
		if slices.Contains(g.teams[t], id) {
			return t
		}
	}
	return -1
}

// voters: quem do time da vez vota (no ar, sem o mestre). Time so com o mestre: ele vota.
func (g *grade) voters(r *Room) []string {
	var out []string
	for _, id := range g.teams[g.turn] {
		if p := r.byID(id); p != nil && p.online() && id != g.masters[g.turn] {
			out = append(out, id)
		}
	}
	if len(out) == 0 && g.masters[g.turn] != "" {
		out = []string{g.masters[g.turn]}
	}
	return out
}

func (g *grade) remaining(t int) int {
	n := 0
	for _, c := range g.cells {
		if c.Kind == t && !c.Open {
			n++
		}
	}
	return n
}

func (g *grade) finish(r *Room, winner int, why string) {
	g.phase, g.winner, g.why = "done", winner, why
	for t := range 2 {
		for _, id := range g.teams[t] {
			if p := r.byID(id); p != nil {
				if t == winner {
					p.Score = 10
				} else {
					p.Score = g.total(t) - g.remaining(t) // o que o time revelou
				}
			}
		}
	}
	r.Timer(gdDone)
}

func (g *grade) endTurn(r *Room) {
	g.turn = 1 - g.turn
	g.newClue(r)
}

// resolve: revela a mais votada (empate = sorteio entre as empatadas).
func (g *grade) resolve(r *Room) {
	tally := map[int]int{}
	for _, v := range g.votes {
		tally[v]++
	}
	var top []int
	best := 0
	for v, n := range tally {
		switch {
		case n > best:
			top, best = []int{v}, n
		case n == best:
			top = append(top, v)
		}
	}
	if len(top) == 0 {
		g.endTurn(r)
		return
	}
	slices.Sort(top)
	choice := top[pick(len(top))]
	if choice < 0 {
		g.endTurn(r)
		return
	}
	c := &g.cells[choice]
	c.Open = true
	switch {
	case c.Kind == gdMaldit:
		g.finish(r, 1-g.turn, "maldita")
	case g.remaining(gdLilas) == 0:
		g.finish(r, gdLilas, "todas")
	case g.remaining(gdOuro) == 0:
		g.finish(r, gdOuro, "todas")
	case c.Kind != g.turn:
		g.endTurn(r)
	default:
		g.guessed++
		if g.left--; g.left <= 0 {
			g.endTurn(r)
			return
		}
		g.voteClock(r)
	}
}

func (g *grade) Timeout(r *Room) {
	switch g.phase {
	case "clue":
		g.endTurn(r)
	case "guess":
		g.resolve(r)
	case "done":
		r.Finish()
	}
}

// checkGridClue: uma palavra so, que nao e nem contem nenhuma palavra da grade.
func (g *grade) checkGridClue(h string) error {
	if err := checkClue(h, "", nil); err != nil {
		return err
	}
	for _, c := range g.cells {
		if derived(h, c.Word) {
			return errors.New("a pista não pode ser nem conter uma palavra da grade")
		}
	}
	return nil
}

func (g *grade) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "shuffle":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase == "teams" {
			g.shuffleTeams(r)
		}
	case "go":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "teams" {
			return nil
		}
		if len(g.teams[0]) < 2 || len(g.teams[1]) < 2 {
			return errors.New("cada time precisa de pelo menos 2 pessoas")
		}
		g.begin(r)
	case "clue":
		if g.phase != "clue" {
			return nil
		}
		if p.ID != g.masters[g.turn] {
			return errors.New("só o mestre da vez dá a pista")
		}
		var c struct {
			Word string `json:"word"`
			N    int    `json:"n"`
		}
		if json.Unmarshal(data, &c) != nil {
			return errors.New("pista inválida")
		}
		c.Word = strings.TrimSpace(c.Word)
		if c.N < 1 || c.N > 9 {
			return errors.New("o número vai de 1 a 9")
		}
		if err := g.checkGridClue(c.Word); err != nil {
			return err
		}
		g.clue = gdClue{Team: g.turn, Word: strings.ToUpper(c.Word), N: c.N}
		g.log = append(g.log, g.clue)
		g.phase, g.left = "guess", c.N+1
		g.voteClock(r)
	case "vote":
		if g.phase != "guess" {
			return nil
		}
		if !slices.Contains(g.voters(r), p.ID) {
			return errors.New("agora é o time da vez que vota")
		}
		var i int
		if json.Unmarshal(data, &i) != nil || i < -1 || i >= gdCells || i >= 0 && g.cells[i].Open {
			return errors.New("escolha uma palavra fechada")
		}
		if i == -1 && g.guessed == 0 {
			return errors.New("arrisque pelo menos uma antes de passar")
		}
		g.votes[p.ID] = i
		g.maybeResolve(r)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *grade) maybeResolve(r *Room) {
	vs := g.voters(r)
	if len(vs) > 0 && !slices.ContainsFunc(vs, func(id string) bool { _, ok := g.votes[id]; return !ok }) {
		g.resolve(r)
	}
}

func (g *grade) Left(r *Room, p *Player) {
	t := g.teamOf(p.ID)
	if t < 0 {
		return
	}
	g.teams[t] = slices.DeleteFunc(g.teams[t], func(id string) bool { return id == p.ID })
	if g.phase == "done" {
		return
	}
	if len(g.teams[t]) == 0 {
		if g.phase == "teams" {
			r.Finish()
			return
		}
		g.finish(r, 1-t, "saiu")
		return
	}
	if g.masters[t] == p.ID {
		g.masters[t] = g.pickMaster(r, t)
	}
	if g.phase == "guess" && t == g.turn {
		delete(g.votes, p.ID)
		g.maybeResolve(r)
	}
}

type gdCellView struct {
	Word string `json:"word"`
	Kind int    `json:"kind"` // -1 = segredo
	Open bool   `json:"open"`
}

type gdView struct {
	Phase     string         `json:"phase"`
	Teams     [2][]string    `json:"teams"`
	Masters   [2]string      `json:"masters"`
	Turn      int            `json:"turn"`
	Cells     []gdCellView   `json:"cells,omitempty"`
	Clue      gdClue         `json:"clue"`
	Left      int            `json:"left"`
	Votes     map[string]int `json:"votes,omitempty"`
	Remaining [2]int         `json:"remaining"`
	Winner    int            `json:"winner"`
	Why       string         `json:"why,omitempty"`
	Log       []gdClue       `json:"log,omitempty"`
	Master    bool           `json:"master"` // quem ve: e mestre (ve a chave)
	Team      int            `json:"team"`   // time de quem ve; -1 = telao
}

func (g *grade) View(_ *Room, p *Player) any {
	v := gdView{Phase: g.phase, Teams: g.teams, Masters: g.masters, Turn: g.turn, Clue: g.clue, Left: g.left,
		Votes: g.votes, Remaining: [2]int{g.remaining(gdLilas), g.remaining(gdOuro)}, Winner: g.winner, Why: g.why, Log: g.log, Team: -1}
	if p != nil {
		v.Team = g.teamOf(p.ID)
		v.Master = slices.Contains(g.masters[:], p.ID)
	}
	if g.phase == "teams" {
		return v
	}
	for _, c := range g.cells {
		cv := gdCellView{Word: strings.ToUpper(c.Word), Kind: -1, Open: c.Open}
		if c.Open || v.Master || g.phase == "done" {
			cv.Kind = c.Kind
		}
		v.Cells = append(v.Cells, cv)
	}
	return v
}

// total: palavras do time (quem comeca tem 9; o outro, 8).
func (g *grade) total(t int) int {
	if t == g.first {
		return 9
	}
	return 8
}
