package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Stop de Imagens (#108): o telao mostra uma foto cheia de coisas e algumas letras
// sorteadas. Cada um escreve, para cada letra, algo que aparece na foto comecando
// com ela. Quem terminar grita STOP. Na conferencia, letra por letra, a sala pode
// votar contra e o anfitriao da a palavra final (aceita ou recusa, "a minha devia
// valer!"). Resposta valida e unica vale mais que repetida. As fotos vem de
// data/stop-imagens (Wikimedia, so por URL).

const (
	siShow   = 4 * time.Second
	siGrace  = 3 * time.Second
	siVote   = 40 * time.Second
	siResult = 8 * time.Second

	siUnique, siRepeated = 10, 5
	siImgHost            = "https://upload.wikimedia.org/"
)

type siImage struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Author  string `json:"author,omitempty"`
	License string `json:"license,omitempty"`
}

type siOptions struct {
	Images  []siImage `json:"images"`
	Letters int       `json:"letters"`
	Rounds  int       `json:"rounds"`
	Seconds int       `json:"seconds"`
}

// siGroup: quem deu a mesma resposta para a letra.
type siGroup struct {
	Key     string
	Text    string
	Players []string
	Reject  map[string]bool
	Judge   int // 0 = a sala decide; 1 = anfitriao aceitou; -1 = recusou
}

type stopimg struct {
	opt     siOptions
	phase   string // show | write | stop | vote | result
	round   int
	img     siImage
	letters []string
	stopper string
	answers map[string][]string
	cat     int
	groups  []*siGroup
	ready   map[string]bool
	gained  map[string]int
}

func stopimgDef() Def {
	return Def{ID: "stopimg", Name: "Stop de Imagens", Min: 2,
		About: "Uma foto e algumas letras: escreva o que você vê na imagem começando com cada letra!",
		New: func(raw json.RawMessage) (Game, error) {
			o := siOptions{Letters: 4, Rounds: 3, Seconds: 90}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			var imgs []siImage
			for _, x := range o.Images[:min(len(o.Images), 20)] {
				if !strings.HasPrefix(x.URL, siImgHost) || len(x.URL) > 400 || strings.ContainsAny(x.URL, "\"'<> ") {
					continue
				}
				imgs = append(imgs, siImage{x.URL, tidy(x.Title, 40), tidy(x.Author, 60), tidy(x.License, 30)})
			}
			if len(imgs) == 0 {
				return nil, errors.New("sem fotos: o Stop de Imagens precisa de internet no celular do anfitrião")
			}
			o.Images = imgs
			o.Letters = min(max(o.Letters, 3), 6)
			o.Rounds = min(max(o.Rounds, 1), len(imgs))
			o.Seconds = min(max(o.Seconds, 30), 300)
			return &stopimg{opt: o}, nil
		}}
}

func (g *stopimg) Start(r *Room) { g.nextRound(r) }

func (g *stopimg) nextRound(r *Room) {
	g.img = g.opt.Images[g.round%len(g.opt.Images)]
	g.round++
	abc := strings.Split(adLetters, "")
	shuffle(abc)
	g.letters = abc[:g.opt.Letters]
	slices.Sort(g.letters)
	g.phase, g.stopper, g.answers, g.gained = "show", "", map[string][]string{}, map[string]int{}
	r.Timer(siShow)
}

func (g *stopimg) fits(i int, a string) bool {
	return strings.HasPrefix(fold(a), strings.ToLower(g.letters[i]))
}

func (g *stopimg) Timeout(r *Room) {
	switch g.phase {
	case "show":
		g.phase = "write"
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "write":
		g.phase = "stop"
		r.Timer(siGrace)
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

func (g *stopimg) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "answers", "stop":
		if g.phase != "write" && g.phase != "stop" {
			return nil
		}
		var list []string
		if json.Unmarshal(data, &list) != nil || len(list) > len(g.letters) {
			return errors.New("respostas inválidas")
		}
		mine := make([]string, len(g.letters))
		for i, a := range list {
			mine[i] = tidy(a, adAnswer)
		}
		g.answers[p.ID] = mine
		if kind == "stop" && g.phase == "write" {
			for i, a := range mine {
				if !g.fits(i, a) {
					return errors.New("para gritar STOP, preencha todas as letras")
				}
			}
			g.phase, g.stopper = "stop", p.ID
			r.Timer(siGrace)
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
			if x.Key == v.Key && !slices.Contains(x.Players, p.ID) {
				x.Reject[p.ID] = v.On
			}
		}
	case "judge": // anfitriao: 1 aceita, -1 recusa, 0 devolve para a sala
		if !r.controls(p) {
			return errHostOnly
		}
		var v struct {
			Key string
			OK  int
		}
		if g.phase != "vote" || json.Unmarshal(data, &v) != nil {
			return nil
		}
		for _, x := range g.groups {
			if x.Key == v.Key {
				x.Judge = min(max(v.OK, -1), 1)
			}
		}
	case "ready":
		if g.phase != "vote" {
			return nil
		}
		if r.controls(p) { // o anfitriao pode fechar a letra de uma vez
			var all bool
			if json.Unmarshal(data, &all) == nil && all {
				g.closeVote(r)
				return nil
			}
		}
		g.ready[p.ID] = true
		for _, x := range r.Players() {
			if x.online() && !g.ready[x.ID] {
				return nil
			}
		}
		g.closeVote(r)
	}
	return nil
}

func (g *stopimg) startVote(r *Room, i int) {
	for ; i < len(g.letters); i++ {
		g.groups = nil
		for _, p := range r.Players() {
			if a := g.answers[p.ID]; a != nil && g.fits(i, a[i]) {
				k := fold(a[i])
				j := slices.IndexFunc(g.groups, func(x *siGroup) bool { return x.Key == k })
				if j < 0 {
					g.groups = append(g.groups, &siGroup{Key: k, Text: a[i], Reject: map[string]bool{}})
					j = len(g.groups) - 1
				}
				g.groups[j].Players = append(g.groups[j].Players, p.ID)
			}
		}
		if len(g.groups) > 0 {
			g.cat, g.phase, g.ready = i, "vote", map[string]bool{}
			r.Timer(siVote)
			return
		}
	}
	g.phase = "result"
	r.Timer(siResult)
}

// rejected: o anfitriao decide; sem decisao, cai se mais da metade dos outros foi contra.
func (g *stopimg) rejected(r *Room, x *siGroup) bool {
	if x.Judge != 0 {
		return x.Judge < 0
	}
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

func (g *stopimg) closeVote(r *Room) {
	for _, x := range g.groups {
		if g.rejected(r, x) {
			continue
		}
		pts := siUnique
		if len(x.Players) > 1 {
			pts = siRepeated
		}
		for _, id := range x.Players {
			if p := r.byID(id); p != nil {
				p.Score += pts
				g.gained[id] += pts
			}
		}
	}
	g.startVote(r, g.cat+1)
}

func (g *stopimg) Left(r *Room, p *Player) {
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
		g.groups = slices.DeleteFunc(g.groups, func(x *siGroup) bool { return len(x.Players) == 0 })
		if len(g.groups) == 0 {
			g.closeVote(r)
		}
	}
}

type siGroupView struct {
	Key      string   `json:"key"`
	Text     string   `json:"text"`
	Players  []string `json:"players"`
	No       int      `json:"no"`
	Judge    int      `json:"judge"`
	Rejected bool     `json:"rejected"`
	Mine     bool     `json:"mine,omitempty"`
	Voted    bool     `json:"voted,omitempty"`
}

type siView struct {
	Phase   string         `json:"phase"`
	Round   int            `json:"round"`
	Rounds  int            `json:"rounds"`
	Image   siImage        `json:"image"`
	Next    string         `json:"next,omitempty"` // foto da próxima rodada (o telão pré-carrega)
	Letters []string       `json:"letters"`
	Stopper string         `json:"stopper,omitempty"`
	Filled  map[string]int `json:"filled,omitempty"`
	Mine    []string       `json:"mine,omitempty"`
	Cat     int            `json:"cat"`
	Groups  []siGroupView  `json:"groups,omitempty"`
	Ready   []string       `json:"ready,omitempty"`
	Gained  map[string]int `json:"gained,omitempty"`
}

func (g *stopimg) View(r *Room, p *Player) any {
	v := siView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Image: g.img, Letters: g.letters, Stopper: g.stopper, Cat: g.cat}
	if g.round < g.opt.Rounds {
		v.Next = g.opt.Images[g.round%len(g.opt.Images)].URL
	}
	switch g.phase {
	case "write", "stop":
		v.Filled = map[string]int{}
		for id, a := range g.answers {
			for i, x := range a {
				if g.fits(i, x) {
					v.Filled[id]++
				}
			}
		}
		if p != nil {
			v.Mine = g.answers[p.ID]
		}
	case "vote":
		for _, x := range g.groups {
			w := siGroupView{Key: x.Key, Text: x.Text, Players: x.Players, Judge: x.Judge, Rejected: g.rejected(r, x)}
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
