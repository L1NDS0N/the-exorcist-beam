package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Adedanha (Stop): sorteia a letra, todos preenchem as categorias, alguem grita
// "STOP!" e a sala valida as respostas por voto, uma categoria de cada vez.

const (
	adLetters = "ABCDEFGHIJLMNOPQRSTUVXZ" // sem K, W e Y
	adAnswer  = 40                        // caracteres por resposta

	adDraw   = 4 * time.Second  // sorteio na tela
	adGrace  = 3 * time.Second  // depois do STOP: chega o que ja estava digitado
	adVote   = 30 * time.Second // por categoria
	adResult = 8 * time.Second  // pontos da rodada

	adAlone, adUnique, adRepeated = 15, 10, 5
)

var adDefault = []string{"Nome", "CEP", "Animal", "Comida", "Objeto", "Profissão"}

type adOptions struct {
	Categories []string `json:"categories"`
	Rounds     int      `json:"rounds"`
	Seconds    int      `json:"seconds"`
}

type adedanha struct {
	opt     adOptions
	phase   string // draw | write | stop | vote | result
	round   int
	letter  string
	used    string // letras ja sorteadas
	stopper string
	answers map[string][]string // id do jogador -> resposta por categoria

	cat    int
	groups []*adGroup
	ready  map[string]bool
	gained map[string]int // pontos da rodada
}

// adGroup junta quem deu a mesma resposta.
type adGroup struct {
	Key     string // texto normalizado
	Text    string
	Players []string
	Reject  map[string]bool // quem votou contra
}

func adedanhaDef() Def {
	return Def{ID: "adedanha", Name: "Adedanha", Min: 2,
		About: "Sai uma letra e todos preenchem as categorias. Quem acabar grita STOP!",
		New: func(raw json.RawMessage) (Game, error) {
			o := adOptions{Categories: adDefault, Rounds: 5, Seconds: 90}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			var cats []string
			for _, c := range o.Categories {
				if c = tidy(c, 24); c != "" && !slices.ContainsFunc(cats, func(x string) bool { return fold(x) == fold(c) }) {
					cats = append(cats, c)
				}
			}
			if len(cats) == 0 || len(cats) > 10 {
				return nil, errors.New("escolha de 1 a 10 categorias")
			}
			o.Categories = cats
			o.Rounds = min(max(o.Rounds, 1), 10)
			o.Seconds = min(max(o.Seconds, 30), 300)
			return &adedanha{opt: o}, nil
		}}
}

func (g *adedanha) Start(r *Room) { g.nextRound(r) }

func (g *adedanha) nextRound(r *Room) {
	g.round++
	var left []string
	for _, l := range strings.Split(adLetters, "") {
		if !strings.Contains(g.used, l) {
			left = append(left, l)
		}
	}
	g.letter = left[pick(len(left))]
	g.used += g.letter
	g.phase, g.stopper, g.answers, g.gained = "draw", "", map[string][]string{}, map[string]int{}
	r.Timer(adDraw)
}

func (g *adedanha) Timeout(r *Room) {
	switch g.phase {
	case "draw":
		g.phase = "write"
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "write":
		g.stop(r, "")
	case "stop":
		g.startVote(r, 0)
	case "vote":
		g.closeVote(r)
	case "result":
		if g.round >= g.opt.Rounds {
			r.Finish()
			return
		}
		g.nextRound(r)
	}
}

func (g *adedanha) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "answers", "stop":
		if g.phase != "write" && g.phase != "stop" {
			return nil // chegou tarde
		}
		var list []string
		if json.Unmarshal(data, &list) != nil || len(list) > len(g.opt.Categories) {
			return errors.New("respostas inválidas")
		}
		mine := make([]string, len(g.opt.Categories))
		for i, a := range list {
			mine[i] = tidy(a, adAnswer)
		}
		g.answers[p.ID] = mine
		if kind == "stop" && g.phase == "write" {
			if slices.ContainsFunc(mine, func(a string) bool { return !g.fits(a) }) {
				return errors.New("para gritar STOP, preencha tudo com a letra " + g.letter)
			}
			g.stop(r, p.Shown())
		}
	case "reject":
		var v struct {
			Key string
			On  bool
		}
		if g.phase != "vote" || json.Unmarshal(data, &v) != nil {
			return nil
		}
		for _, x := range g.groups {
			if x.Key == v.Key && !slices.Contains(x.Players, p.ID) { // ninguem julga a propria resposta
				x.Reject[p.ID] = v.On
			}
		}
	case "ready":
		if g.phase == "vote" {
			g.ready[p.ID] = true
			g.advanceIfReady(r)
		}
	}
	return nil
}

func (g *adedanha) Left(r *Room, p *Player) {
	delete(g.answers, p.ID)
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if g.phase == "vote" {
		for _, x := range g.groups {
			delete(x.Reject, p.ID)
			x.Players = slices.DeleteFunc(x.Players, func(id string) bool { return id == p.ID })
		}
		g.groups = slices.DeleteFunc(g.groups, func(x *adGroup) bool { return len(x.Players) == 0 })
		g.advanceIfReady(r)
	}
}

// fits: preenchida e comecando com a letra da rodada.
func (g *adedanha) fits(a string) bool { return strings.HasPrefix(fold(a), strings.ToLower(g.letter)) }

func (g *adedanha) stop(r *Room, who string) {
	g.phase, g.stopper = "stop", who
	r.Timer(adGrace)
}

// startVote abre a votacao da categoria i; sem nenhuma resposta que caiba, pula.
func (g *adedanha) startVote(r *Room, i int) {
	for ; i < len(g.opt.Categories); i++ {
		g.groups = nil
		for _, p := range r.Players() {
			if a := g.answers[p.ID]; a != nil && g.fits(a[i]) {
				k := fold(a[i])
				j := slices.IndexFunc(g.groups, func(x *adGroup) bool { return x.Key == k })
				if j < 0 {
					g.groups = append(g.groups, &adGroup{Key: k, Text: a[i], Reject: map[string]bool{}})
					j = len(g.groups) - 1
				}
				g.groups[j].Players = append(g.groups[j].Players, p.ID)
			}
		}
		if len(g.groups) > 0 {
			g.cat, g.phase, g.ready = i, "vote", map[string]bool{}
			r.Timer(adVote)
			return
		}
	}
	g.phase = "result"
	r.Timer(adResult)
}

func (g *adedanha) advanceIfReady(r *Room) {
	for _, p := range r.Players() {
		if p.online() && !g.ready[p.ID] {
			return
		}
	}
	g.closeVote(r)
}

// rejected: caiu se mais da metade de quem pode votar (os outros jogadores) foi contra.
func (g *adedanha) rejected(r *Room, x *adGroup) bool {
	no, voters := 0, 0
	for _, p := range r.Players() {
		if slices.Contains(x.Players, p.ID) || !p.online() && !x.Reject[p.ID] {
			continue
		}
		voters++
		if x.Reject[p.ID] {
			no++
		}
	}
	return no*2 > voters
}

// closeVote da os pontos da categoria e segue para a proxima.
func (g *adedanha) closeVote(r *Room) {
	var valid []*adGroup
	for _, x := range g.groups {
		if !g.rejected(r, x) {
			valid = append(valid, x)
		}
	}
	for _, x := range valid {
		pts := adUnique
		switch {
		case len(x.Players) > 1:
			pts = adRepeated
		case len(valid) == 1:
			pts = adAlone
		}
		for _, p := range r.Players() {
			if slices.Contains(x.Players, p.ID) {
				p.Score += pts
				g.gained[p.ID] += pts
			}
		}
	}
	g.startVote(r, g.cat+1)
}

type adGroupView struct {
	Key      string   `json:"key"`
	Text     string   `json:"text"`
	Players  []string `json:"players"`
	No       int      `json:"no"`       // votos contra
	Rejected bool     `json:"rejected"` // com os votos de agora
	Mine     bool     `json:"mine,omitempty"`
	Voted    bool     `json:"voted,omitempty"` // este celular votou contra
}

type adView struct {
	Phase      string         `json:"phase"`
	Round      int            `json:"round"`
	Rounds     int            `json:"rounds"`
	Letter     string         `json:"letter"`
	Categories []string       `json:"categories"`
	Stopper    string         `json:"stopper,omitempty"`
	Filled     map[string]int `json:"filled,omitempty"` // quantas cada um ja preencheu
	Mine       []string       `json:"mine,omitempty"`   // as respostas deste celular
	Cat        int            `json:"cat"`
	Groups     []adGroupView  `json:"groups,omitempty"`
	Ready      []string       `json:"ready,omitempty"`
	Gained     map[string]int `json:"gained,omitempty"`
}

func (g *adedanha) View(r *Room, p *Player) any {
	v := adView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Letter: g.letter, Categories: g.opt.Categories, Stopper: g.stopper, Cat: g.cat}
	switch g.phase {
	case "write", "stop":
		v.Filled = map[string]int{}
		for id, a := range g.answers {
			for _, x := range a {
				if g.fits(x) {
					v.Filled[id]++
				}
			}
		}
		if p != nil {
			v.Mine = g.answers[p.ID]
		}
	case "vote":
		for _, x := range g.groups {
			w := adGroupView{Key: x.Key, Text: x.Text, Players: x.Players, Rejected: g.rejected(r, x)}
			for _, no := range x.Reject {
				if no {
					w.No++
				}
			}
			if p != nil {
				w.Mine, w.Voted = slices.Contains(x.Players, p.ID), x.Reject[p.ID]
			}
			v.Groups = append(v.Groups, w)
		}
		for _, x := range r.Players() {
			if g.ready[x.ID] {
				v.Ready = append(v.Ready, x.ID)
			}
		}
	case "result":
		v.Gained = g.gained
	}
	return v
}
