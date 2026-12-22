package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
)

// Operacao Fantasma: deducao em equipe com papeis secretos. A equipe de caca-fantasmas
// limpa 5 casas assombradas; escondidos entre eles ha fantasmas, que se conhecem.
//
// Cada casa: o lider da vez monta a equipe, todos votam em aberto (maioria aprova;
// 3 equipes recusadas seguidas = a casa fica assombrada). Na casa, cada membro
// escolhe em segredo "limpar" ou "assombrar" (so fantasma pode assombrar).
//
// Regras proprias (nao sao as do The Resistance):
//   - Lanterna: a cada casa limpa, o lider seguinte ganha uma lanterna e espia em
//     segredo a ultima escolha de um membro da equipe anterior (ve "limpou"/"assombrou").
//   - Medium: um caca-fantasma sabe o nome de um fantasma desde o comeco.
//   - Possessao: se a equipe limpar 3 casas, os fantasmas ainda podem virar o jogo
//     apontando juntos quem e o Medium. Acertou = os fantasmas vencem.

const (
	fmTeam    = 60 * time.Second
	fmVote    = 30 * time.Second
	fmMission = 25 * time.Second
	fmReveal  = 6 * time.Second
	fmLamp    = 30 * time.Second
	fmHunt    = 60 * time.Second
	fmWinPts  = 3
	fmMaxRej  = 3
)

// fmSizes[n] = tamanho da equipe em cada casa, para n jogadores.
var fmSizes = map[int][5]int{
	4: {2, 2, 2, 3, 3}, 5: {2, 3, 2, 3, 3}, 6: {2, 3, 4, 3, 4}, 7: {2, 3, 3, 4, 4},
	8: {3, 4, 4, 5, 5}, 9: {3, 4, 4, 5, 5}, 10: {3, 4, 4, 5, 5}, 11: {3, 4, 5, 5, 6}, 12: {3, 4, 5, 6, 6},
}

func fmGhosts(n int) int {
	switch {
	case n <= 5:
		return 1
	case n <= 8:
		return 2
	default:
		return 3
	}
}

type fmOptions struct {
	Medium bool `json:"medium"`
}

type fantasma struct {
	opt     fmOptions
	order   []string
	ghosts  []string
	medium  string
	clue    string // fantasma que o medium conhece
	phase   string // team | vote | mission | reveal | lamp | hunt | end
	leader  int
	house   int      // 0..4
	results []string // "limpa" | "assombrada" por casa
	rejects int
	team    []string
	votes   map[string]bool
	cards   map[string]bool // true = assombrou
	lastVot map[string]bool // votos revelados da ultima equipe
	haunts  int             // quantos assombraram na ultima casa
	prev    []string        // equipe da ultima casa (para a lanterna)
	prevC   map[string]bool
	lamp    map[string]map[string]bool // quem espiou -> alvo -> assombrou
	hunt    map[string]string          // fantasma -> palpite de medium
	winner  string                     // equipe | fantasmas
	why     string
}

func fantasmaDef() Def {
	return Def{ID: "fantasma", Name: "Operação Fantasma", Min: 4,
		About: "Papéis secretos: limpe as casas assombradas e descubra quem é fantasma no grupo.",
		New: func(raw json.RawMessage) (Game, error) {
			o := fmOptions{Medium: true}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			return &fantasma{opt: o}, nil
		}}
}

func (g *fantasma) Check(n int) error {
	if n < 4 || n > MaxPlayers {
		return errors.New("Operação Fantasma é de 4 a 12 jogadores")
	}
	return nil
}

func (g *fantasma) Start(r *Room) {
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
	}
	ids := slices.Clone(g.order)
	for i := len(ids) - 1; i > 0; i-- { // embaralha
		j := pick(i + 1)
		ids[i], ids[j] = ids[j], ids[i]
	}
	k := fmGhosts(len(ids))
	g.ghosts = slices.Clone(ids[:k])
	if g.opt.Medium {
		g.medium = ids[k]
		g.clue = g.ghosts[pick(k)]
	}
	g.lamp, g.leader = map[string]map[string]bool{}, pick(len(g.order))
	g.newTeam(r)
}

func (g *fantasma) size() int {
	s := fmSizes[min(max(len(g.order), 4), 12)][g.house]
	return min(s, len(g.order))
}

func (g *fantasma) isGhost(id string) bool { return slices.Contains(g.ghosts, id) }
func (g *fantasma) leaderID() string       { return g.order[g.leader%len(g.order)] }

func (g *fantasma) newTeam(r *Room) {
	g.phase, g.team, g.votes, g.cards = "team", nil, nil, nil
	r.Timer(fmTeam)
}

func (g *fantasma) nextLeader() { g.leader = (g.leader + 1) % len(g.order) }

func (g *fantasma) startVote(r *Room) {
	g.phase, g.votes = "vote", map[string]bool{}
	r.Timer(fmVote)
}

func (g *fantasma) countVotes(r *Room) {
	for _, id := range g.order { // quem nao votou aprova
		if _, ok := g.votes[id]; !ok {
			g.votes[id] = true
		}
	}
	yes := 0
	for _, v := range g.votes {
		if v {
			yes++
		}
	}
	g.lastVot = g.votes
	if yes*2 > len(g.order) {
		g.rejects, g.phase, g.cards = 0, "mission", map[string]bool{}
		r.Timer(fmMission)
		return
	}
	g.rejects++
	g.nextLeader()
	if g.rejects >= fmMaxRej {
		g.rejects, g.haunts, g.prev = 0, -1, nil
		g.closeHouse(r, "assombrada")
		return
	}
	g.newTeam(r)
}

func (g *fantasma) playMission(r *Room) {
	g.haunts = 0
	for _, id := range g.team {
		if g.cards[id] {
			g.haunts++
		}
	}
	g.prev, g.prevC = g.team, g.cards
	need := 1
	if g.house == 3 && len(g.order) >= 7 { // a 4a casa resiste a um fantasma sozinho
		need = 2
	}
	res := "limpa"
	if g.haunts >= need {
		res = "assombrada"
	}
	g.nextLeader()
	g.closeHouse(r, res)
}

func (g *fantasma) closeHouse(r *Room, res string) {
	g.results = append(g.results, res)
	g.house++
	g.phase = "reveal"
	r.Timer(fmReveal)
}

func (g *fantasma) count(res string) int {
	n := 0
	for _, x := range g.results {
		if x == res {
			n++
		}
	}
	return n
}

// afterReveal: decide o fim ou segue (com lanterna se a casa foi limpa).
func (g *fantasma) afterReveal(r *Room) {
	switch {
	case g.count("assombrada") >= 3:
		g.finish(r, "fantasmas", "três casas ficaram assombradas")
	case g.count("limpa") >= 3 && g.medium != "":
		g.phase, g.hunt = "hunt", map[string]string{}
		r.Timer(fmHunt)
	case g.count("limpa") >= 3:
		g.finish(r, "equipe", "três casas limpas")
	case g.results[len(g.results)-1] == "limpa" && len(g.prev) > 0:
		g.phase = "lamp"
		r.Timer(fmLamp)
	default:
		g.newTeam(r)
	}
}

func (g *fantasma) resolveHunt(r *Room) {
	votes := map[string]int{}
	for _, v := range g.hunt {
		votes[v]++
	}
	best, top := "", 0
	for _, id := range g.order {
		if votes[id] > top {
			best, top = id, votes[id]
		}
	}
	if best != "" && best == g.medium && top*2 > len(g.ghosts) {
		g.finish(r, "fantasmas", "os fantasmas possuíram o Médium")
		return
	}
	g.finish(r, "equipe", "três casas limpas e o Médium escapou")
}

func (g *fantasma) finish(r *Room, winner, why string) {
	g.winner, g.why, g.phase = winner, why, "end"
	for _, p := range r.Players() {
		if (winner == "fantasmas") == g.isGhost(p.ID) {
			p.Score += fmWinPts
			if p.ID == g.medium {
				p.Score += 2 // o Medium que sobreviveu
			}
		}
	}
	r.Finish()
}

func (g *fantasma) Timeout(r *Room) {
	switch g.phase {
	case "team": // o lider demorou: equipe sorteada a partir dele
		g.team = nil
		for i := 0; len(g.team) < g.size(); i++ {
			g.team = append(g.team, g.order[(g.leader+i)%len(g.order)])
		}
		g.startVote(r)
	case "vote":
		g.countVotes(r)
	case "mission":
		g.playMission(r)
	case "reveal":
		g.afterReveal(r)
	case "lamp":
		g.newTeam(r)
	case "hunt":
		g.resolveHunt(r)
	}
}

func (g *fantasma) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if !slices.Contains(g.order, p.ID) {
		return errors.New("você está só assistindo")
	}
	switch kind {
	case "team":
		if g.phase != "team" || p.ID != g.leaderID() {
			return errors.New("só o líder monta a equipe agora")
		}
		var ids []string
		_ = json.Unmarshal(data, &ids)
		slices.Sort(ids)
		ids = slices.Compact(ids)
		if len(ids) != g.size() {
			return errors.New("a equipe desta casa precisa de " + strconv.Itoa(g.size()) + " pessoas")
		}
		for _, id := range ids {
			if !slices.Contains(g.order, id) {
				return errors.New("essa pessoa não está jogando")
			}
		}
		g.team = ids
		g.startVote(r)
	case "vote":
		if g.phase != "vote" {
			return errors.New("não é hora de votar")
		}
		var yes bool
		if json.Unmarshal(data, &yes) != nil {
			return errors.New("voto inválido")
		}
		g.votes[p.ID] = yes
		if len(g.votes) == len(g.order) {
			g.countVotes(r)
		}
	case "card":
		if g.phase != "mission" || !slices.Contains(g.team, p.ID) {
			return errors.New("você não está nesta equipe")
		}
		var haunt bool
		_ = json.Unmarshal(data, &haunt)
		if haunt && !g.isGhost(p.ID) {
			return errors.New("só fantasma pode assombrar")
		}
		g.cards[p.ID] = haunt
		if len(g.cards) == len(g.team) {
			g.playMission(r)
		}
	case "lamp":
		if g.phase != "lamp" || p.ID != g.leaderID() {
			return errors.New("só o líder usa a lanterna agora")
		}
		var id string
		_ = json.Unmarshal(data, &id)
		if !slices.Contains(g.prev, id) || id == p.ID {
			return errors.New("espie alguém da equipe anterior")
		}
		if g.lamp[p.ID] == nil {
			g.lamp[p.ID] = map[string]bool{}
		}
		g.lamp[p.ID][id] = g.prevC[id]
		g.newTeam(r)
	case "hunt":
		if g.phase != "hunt" || !g.isGhost(p.ID) {
			return errors.New("só os fantasmas caçam o Médium")
		}
		var id string
		_ = json.Unmarshal(data, &id)
		if !slices.Contains(g.order, id) || g.isGhost(id) {
			return errors.New("aponte um caça-fantasmas")
		}
		g.hunt[p.ID] = id
		if len(g.hunt) == len(g.ghosts) {
			g.resolveHunt(r)
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *fantasma) Left(r *Room, p *Player) {
	i := slices.Index(g.order, p.ID)
	if i < 0 {
		return
	}
	if g.isGhost(p.ID) && len(g.ghosts) == 1 {
		g.finish(r, "equipe", "o último fantasma fugiu da sala")
		return
	}
	if len(g.order) <= 3 {
		r.Finish()
		return
	}
	lead := g.leaderID()
	g.order = slices.Delete(g.order, i, i+1)
	g.ghosts = slices.DeleteFunc(g.ghosts, func(id string) bool { return id == p.ID })
	if g.medium == p.ID {
		g.medium = ""
	}
	if g.clue == p.ID && len(g.ghosts) > 0 {
		g.clue = g.ghosts[0]
	}
	if j := slices.Index(g.order, lead); j >= 0 {
		g.leader = j
	} else {
		g.leader %= len(g.order)
	}
	delete(g.votes, p.ID)
	if slices.Contains(g.team, p.ID) || lead == p.ID && (g.phase == "team" || g.phase == "lamp") {
		g.newTeam(r) // equipe desfeita: monta de novo
		return
	}
	switch {
	case g.phase == "vote" && len(g.votes) == len(g.order):
		g.countVotes(r)
	case g.phase == "hunt" && len(g.hunt) >= len(g.ghosts):
		g.resolveHunt(r)
	}
}

type fmView struct {
	Phase   string          `json:"phase"`
	Leader  string          `json:"leader"`
	House   int             `json:"house"`
	Size    int             `json:"size"`
	Need    int             `json:"need"` // assombros que derrubam esta casa
	Results []string        `json:"results"`
	Rejects int             `json:"rejects"`
	Team    []string        `json:"team,omitempty"`
	Voted   []string        `json:"voted,omitempty"`  // quem ja votou (sem o voto)
	Played  []string        `json:"played,omitempty"` // quem ja escolheu na casa
	Votes   map[string]bool `json:"votes,omitempty"`  // ultimos votos revelados
	Haunts  int             `json:"haunts"`           // -1 = casa perdida por recusas
	Prev    []string        `json:"prev,omitempty"`
	Ghosts  int             `json:"ghosts"`
	Medium  bool            `json:"medium"`
	Winner  string          `json:"winner,omitempty"`
	Why     string          `json:"why,omitempty"`
	// so no fim
	Roles map[string]string `json:"roles,omitempty"`
	// so no celular de cada um
	Role    string          `json:"role,omitempty"` // fantasma | medium | equipe
	Friends []string        `json:"friends,omitempty"`
	Clue    string          `json:"clue,omitempty"`
	Seen    map[string]bool `json:"seen,omitempty"` // o que a lanterna mostrou
	MyVote  *bool           `json:"myVote,omitempty"`
	MyCard  *bool           `json:"myCard,omitempty"`
	MyHunt  string          `json:"myHunt,omitempty"`
}

func (g *fantasma) View(_ *Room, p *Player) any {
	v := fmView{Phase: g.phase, Leader: g.leaderID(), House: g.house, Results: g.results, Rejects: g.rejects,
		Team: g.team, Votes: g.lastVot, Haunts: g.haunts, Prev: g.prev, Ghosts: len(g.ghosts), Medium: g.medium != "",
		Winner: g.winner, Why: g.why, Need: 1}
	if g.house < 5 {
		v.Size = g.size()
		if g.house == 3 && len(g.order) >= 7 {
			v.Need = 2
		}
	}
	for _, id := range g.order {
		if _, ok := g.votes[id]; ok && g.phase == "vote" {
			v.Voted = append(v.Voted, id)
		}
		if _, ok := g.cards[id]; ok && g.phase == "mission" {
			v.Played = append(v.Played, id)
		}
	}
	if g.phase == "end" {
		v.Roles = map[string]string{}
		for _, id := range g.order {
			v.Roles[id] = g.role(id)
		}
	}
	if p == nil || !slices.Contains(g.order, p.ID) {
		return v
	}
	v.Role = g.role(p.ID)
	switch v.Role {
	case "fantasma":
		v.Friends = slices.DeleteFunc(slices.Clone(g.ghosts), func(id string) bool { return id == p.ID })
		if h, ok := g.hunt[p.ID]; ok {
			v.MyHunt = h
		}
	case "medium":
		v.Clue = g.clue
	}
	v.Seen = g.lamp[p.ID]
	if x, ok := g.votes[p.ID]; ok && g.phase == "vote" {
		v.MyVote = &x
	}
	if x, ok := g.cards[p.ID]; ok && g.phase == "mission" {
		v.MyCard = &x
	}
	return v
}

func (g *fantasma) role(id string) string {
	switch {
	case g.isGhost(id):
		return "fantasma"
	case id == g.medium:
		return "medium"
	default:
		return "equipe"
	}
}
