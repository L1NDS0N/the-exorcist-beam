package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Memes: cada rodada sorteia um modelo do memegen.link; cada um escreve a legenda
// no celular; as legendas aparecem no telao sem autor e todos votam pelo celular.
// Quem tiver mais votos na rodada ganha 1 ponto (empate = todos os mais votados).
// O projetor guarda so o id do modelo: a imagem vem do memegen direto no navegador.

const (
	memeVoteFor   = 40 * time.Second
	memeRevealFor = 8 * time.Second
	memeMaxText   = 60
)

// memeTemplates sao modelos do memegen.link conhecidos e sem texto fixo.
var memeTemplates = strings.Split("drake,db,ds,gru,cmm,pigeon,fry,buzz,doge,fine,spongebob,mordor,astronaut,rollsafe,"+
	"pooh,stonks,both,kermit,yuno,aag,success,wonka,philosoraptor,xy,ggg,blb,bad,older,iw,mb,afraid,ackbar,"+
	"aint-got-time,chosen,disastergirl,exit,fwp,grumpycat,interesting,leo,morpheus,officespace,sad-biden,sohappy,"+
	"spiderman,toohigh,winter,woman-cat,harold,headaches", ",")

type memeOptions struct {
	Rounds  int `json:"rounds"`
	Seconds int `json:"seconds"` // para escrever
}

type memeEntry struct {
	author string
	top    string
	bottom string
	votes  int
}

type memes struct {
	opt      memeOptions
	phase    string // write | vote | reveal
	round    int
	template string
	used     map[string]bool
	written  map[string]*memeEntry // quem escreveu -> legenda
	order    []*memeEntry          // ordem embaralhada mostrada na votacao
	voted    map[string]int        // quem votou -> indice em order
	winners  []string
}

func memesDef() Def {
	return Def{ID: "memes", Name: "Memes", Min: 3,
		About: "Cada um legenda o mesmo meme no celular; a sala vota na melhor pelo telão.",
		New: func(raw json.RawMessage) (Game, error) {
			o := memeOptions{Rounds: 5, Seconds: 60}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds, o.Seconds = min(max(o.Rounds, 1), 10), min(max(o.Seconds, 30), 180)
			return &memes{opt: o, used: map[string]bool{}}, nil
		}}
}

func (g *memes) Start(r *Room) { g.next(r) }

func (g *memes) next(r *Room) {
	if g.round >= g.opt.Rounds {
		r.Finish()
		return
	}
	g.round++
	left := slices.DeleteFunc(slices.Clone(memeTemplates), func(t string) bool { return g.used[t] })
	if len(left) == 0 {
		g.used, left = map[string]bool{}, memeTemplates
	}
	g.template = left[pick(len(left))]
	g.used[g.template] = true
	g.phase, g.written, g.order, g.voted, g.winners = "write", map[string]*memeEntry{}, nil, map[string]int{}, nil
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *memes) online(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return !p.online() })
}

func (g *memes) toVote(r *Room) {
	for _, e := range g.written {
		g.order = append(g.order, e)
	}
	slices.SortFunc(g.order, func(a, b *memeEntry) int { return strings.Compare(a.author, b.author) })
	for i := len(g.order) - 1; i > 0; i-- { // embaralha para ninguem deduzir o autor
		j := pick(i + 1)
		g.order[i], g.order[j] = g.order[j], g.order[i]
	}
	if len(g.order) < 2 { // sem disputa: so mostra o que teve (sem voto, sem ponto)
		g.reveal(r)
		return
	}
	g.phase = "vote"
	r.Timer(memeVoteFor)
}

func (g *memes) reveal(r *Room) {
	g.phase = "reveal"
	best := 1
	for _, e := range g.order {
		best = max(best, e.votes)
	}
	for _, e := range g.order {
		if e.votes == best {
			if p := r.byID(e.author); p != nil {
				p.Score++
				g.winners = append(g.winners, p.ID)
			}
		}
	}
	r.Timer(memeRevealFor)
}

func (g *memes) Timeout(r *Room) {
	switch g.phase {
	case "write":
		g.toVote(r)
	case "vote":
		g.reveal(r)
	default:
		g.next(r)
	}
}

// voters: quem pode votar (esta online e tem alguma legenda alheia para escolher).
func (g *memes) allVoted(r *Room) bool {
	for _, p := range g.online(r) {
		if _, ok := g.voted[p.ID]; !ok && slices.ContainsFunc(g.order, func(e *memeEntry) bool { return e.author != p.ID }) {
			return false
		}
	}
	return true
}

func (g *memes) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "caption":
		if g.phase != "write" {
			return errors.New("a hora de escrever acabou")
		}
		var c struct{ Top, Bottom string }
		if json.Unmarshal(data, &c) != nil {
			return errors.New("legenda inválida")
		}
		c.Top, c.Bottom = tidy(c.Top, memeMaxText), tidy(c.Bottom, memeMaxText)
		if c.Top == "" && c.Bottom == "" {
			delete(g.written, p.ID)
			return nil
		}
		g.written[p.ID] = &memeEntry{author: p.ID, top: c.Top, bottom: c.Bottom}
		if len(g.written) >= len(g.online(r)) {
			g.toVote(r)
		}
	case "vote":
		if g.phase != "vote" {
			return errors.New("não é hora de votar")
		}
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.order) {
			return errors.New("voto inválido")
		}
		if g.order[i].author == p.ID {
			return errors.New("não vale votar no seu")
		}
		if old, ok := g.voted[p.ID]; ok {
			g.order[old].votes--
		}
		g.voted[p.ID] = i
		g.order[i].votes++
		if g.allVoted(r) {
			g.reveal(r)
		}
	case "skip":
		if !r.controls(p) {
			return errHostOnly
		}
		g.Timeout(r)
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *memes) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	switch g.phase {
	case "write":
		delete(g.written, p.ID)
		if len(g.written) > 0 && len(g.written) >= len(g.online(r)) {
			g.toVote(r)
		}
	case "vote":
		if i, ok := g.voted[p.ID]; ok {
			g.order[i].votes--
			delete(g.voted, p.ID)
		}
		if g.allVoted(r) {
			g.reveal(r)
		}
	}
}

type memeCaption struct {
	Top    string `json:"top"`
	Bottom string `json:"bottom"`
	Mine   bool   `json:"mine,omitempty"`
	Votes  int    `json:"votes,omitempty"`  // so no resultado
	Author string `json:"author,omitempty"` // so no resultado
}

type memeView struct {
	Phase    string        `json:"phase"`
	Round    int           `json:"round"`
	Rounds   int           `json:"rounds"`
	Template string        `json:"template"`
	Done     []string      `json:"done"`              // quem ja escreveu / votou
	Mine     *memeCaption  `json:"mine,omitempty"`    // a legenda deste celular (fase write)
	Entries  []memeCaption `json:"entries,omitempty"` // na votacao e no resultado
	Vote     *int          `json:"vote,omitempty"`    // em quem este celular votou
	Winners  []string      `json:"winners,omitempty"`
}

func (g *memes) View(_ *Room, p *Player) any {
	v := memeView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Template: g.template, Done: []string{}, Winners: g.winners}
	if g.phase == "write" {
		for id := range g.written {
			v.Done = append(v.Done, id)
		}
		if p != nil {
			if e := g.written[p.ID]; e != nil {
				v.Mine = &memeCaption{Top: e.top, Bottom: e.bottom}
			}
		}
	} else {
		for id := range g.voted {
			v.Done = append(v.Done, id)
		}
		for _, e := range g.order {
			c := memeCaption{Top: e.top, Bottom: e.bottom, Mine: p != nil && p.ID == e.author}
			if g.phase == "reveal" {
				c.Votes, c.Author = e.votes, e.author
			}
			v.Entries = append(v.Entries, c)
		}
		if p != nil {
			if i, ok := g.voted[p.ID]; ok {
				v.Vote = &i
			}
		}
	}
	slices.Sort(v.Done)
	return v
}
