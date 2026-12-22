package games

import (
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Jogo da Memoria (#108): cartas viradas no telao. Por turnos, quem esta na vez
// escolhe 2 pelo celular (ou o anfitriao escolhe por quem joga sem celular): par
// certo = ponto e joga de novo; errou, as cartas desviram e passa a vez. No modo
// cooperativo todos viram cartas juntos contra o relogio.
//
// As imagens vem do navegador de quem cria (data/memoria + fontes abertas) e so
// as cartas viradas vao para as telas.

const (
	jmPeek  = 2 * time.Second // par errado fica a mostra
	jmMaxID = 18              // pares no 6x6
)

type jmImage struct {
	Img   string `json:"img"`
	Label string `json:"label"`
}

type jmOptions struct {
	Grid    string    `json:"grid"`    // 4x4 | 6x4 | 6x6
	Mode    string    `json:"mode"`    // turnos | coop
	Seconds int       `json:"seconds"` // tempo total do cooperativo
	Theme   string    `json:"theme"`
	Credit  string    `json:"credit"`
	Images  []jmImage `json:"images"` // uma por par
}

type memoria struct {
	opt      jmOptions
	cols     int
	rows     int
	cards    []int    // par de cada posicao
	owner    []string // quem achou ("" = virada para baixo)
	up       []int    // viradas agora (0 a 2)
	phase    string   // play | peek | done
	order    []string
	turn     int
	moves    int
	streak   int
	deadline time.Time
	won      bool
}

// GameImageOK: imagens de jogos com cartas/figuras, so https de fontes abertas sem chave.
func GameImageOK(u string) bool {
	x, err := url.Parse(u)
	if err != nil || x.Scheme != "https" || len(u) > 400 || strings.Contains(x.Path, "..") {
		return false
	}
	switch x.Host {
	case "flagcdn.com":
		return true
	case "fonts.gstatic.com":
		return strings.HasPrefix(x.Path, "/s/e/notoemoji/")
	case "upload.wikimedia.org":
		return strings.HasPrefix(x.Path, "/wikipedia/commons/")
	case "raw.githubusercontent.com":
		return strings.HasPrefix(x.Path, "/PokeAPI/sprites/")
	case "www.themealdb.com":
		return strings.HasPrefix(x.Path, "/images/")
	}
	return false
}

func memoriaDef() Def {
	return Def{ID: "memoria", Name: "Jogo da Memória", Min: 1,
		About: "Cartas viradas no telão: na sua vez, vire duas. Achou o par, pontua e joga de novo. Também dá para jogar em equipe contra o relógio.",
		New: func(raw json.RawMessage) (Game, error) {
			o := jmOptions{Grid: "4x4", Mode: "turnos", Seconds: 180}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			g := &memoria{opt: o}
			switch o.Grid {
			case "6x4":
				g.cols, g.rows = 6, 4
			case "6x6":
				g.cols, g.rows = 6, 6
			default:
				g.opt.Grid, g.cols, g.rows = "4x4", 4, 4
			}
			if o.Mode != "coop" {
				g.opt.Mode = "turnos"
			}
			g.opt.Seconds = min(max(o.Seconds, 30), 900)
			g.opt.Theme, g.opt.Credit = tidy(o.Theme, 40), tidy(o.Credit, 160)
			pairs := g.cols * g.rows / 2
			var imgs []jmImage
			for _, im := range o.Images {
				if GameImageOK(im.Img) && !slices.ContainsFunc(imgs, func(x jmImage) bool { return x.Img == im.Img }) {
					imgs = append(imgs, jmImage{im.Img, tidy(im.Label, 40)})
				}
			}
			if len(imgs) < pairs {
				return nil, errors.New("faltam imagens para essa grade; escolha outro tema ou uma grade menor")
			}
			g.opt.Images = imgs[:pairs]
			return g, nil
		}}
}

func (g *memoria) Start(r *Room) {
	n := g.cols * g.rows
	g.cards = make([]int, n)
	for i := range n {
		g.cards[i] = i / 2
	}
	for i := n - 1; i > 0; i-- { // embaralha
		j := pick(i + 1)
		g.cards[i], g.cards[j] = g.cards[j], g.cards[i]
	}
	g.owner = make([]string, n)
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
	}
	g.phase = "play"
	if g.opt.Mode == "coop" {
		g.deadline = r.m.now().Add(time.Duration(g.opt.Seconds) * time.Second)
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	}
}

func (g *memoria) current() string {
	if len(g.order) == 0 {
		return ""
	}
	return g.order[g.turn%len(g.order)]
}

func (g *memoria) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind != "flip" || g.phase != "play" {
		return nil
	}
	who := p.ID
	if g.opt.Mode == "turnos" && p.ID != g.current() {
		if !r.controls(p) {
			return errors.New("não é a sua vez")
		}
		who = g.current() // o anfitriao vira por quem esta sem celular
	}
	var i int
	if json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.cards) || g.owner[i] != "" || slices.Contains(g.up, i) {
		return nil
	}
	g.up = append(g.up, i)
	if len(g.up) < 2 {
		return nil
	}
	g.moves++
	a, b := g.up[0], g.up[1]
	if g.cards[a] != g.cards[b] {
		g.streak = 0
		g.phase = "peek"
		r.Timer(jmPeek)
		return nil
	}
	g.owner[a], g.owner[b] = who, who
	g.up = nil
	g.streak++
	if g.opt.Mode == "turnos" {
		if q := r.byID(who); q != nil {
			q.Score += 1 + min(g.streak-1, 2) // sequencia de pares vale mais
		}
	}
	if !slices.Contains(g.owner, "") {
		g.finish(r, true)
	}
	return nil
}

func (g *memoria) finish(r *Room, won bool) {
	g.phase, g.won, g.up = "done", won, nil
	if g.opt.Mode == "coop" {
		pairs := 0
		for _, o := range g.owner {
			if o != "" {
				pairs++
			}
		}
		bonus := 0
		if won {
			bonus = int(max(g.deadline.Sub(r.m.now()), 0) / (10 * time.Second))
		}
		for _, p := range r.Players() {
			found := 0
			for _, o := range g.owner {
				if o == p.ID {
					found++
				}
			}
			p.Score = pairs/2 + found/2 + bonus
		}
	}
	r.Finish()
}

func (g *memoria) Timeout(r *Room) {
	switch g.phase {
	case "peek":
		g.up, g.phase = nil, "play"
		if g.opt.Mode == "turnos" {
			g.turn = (g.turn + 1) % max(len(g.order), 1)
		} else if left := g.deadline.Sub(r.m.now()); left > 0 {
			r.Timer(left)
		} else {
			g.finish(r, false)
		}
	case "play":
		if g.opt.Mode == "coop" {
			g.finish(r, false)
		}
	}
}

func (g *memoria) Left(r *Room, p *Player) {
	i := slices.Index(g.order, p.ID)
	if i < 0 {
		return
	}
	cur := g.current()
	g.order = slices.Delete(g.order, i, i+1)
	if len(g.order) == 0 {
		r.Finish()
		return
	}
	if cur == p.ID { // era a vez dele: a vez vai para o proximo
		g.up = nil
		if g.phase == "peek" {
			g.phase = "play"
			r.StopTimer()
		}
		g.turn = i % len(g.order)
	} else if j := slices.Index(g.order, cur); j >= 0 {
		g.turn = j
	}
}

type jmCard struct {
	Img   string `json:"img,omitempty"` // so virada ou achada
	Label string `json:"label,omitempty"`
	Owner string `json:"owner,omitempty"`
	Up    bool   `json:"up,omitempty"`
}

type jmView struct {
	Phase   string   `json:"phase"`
	Mode    string   `json:"mode"`
	Cols    int      `json:"cols"`
	Rows    int      `json:"rows"`
	Theme   string   `json:"theme"`
	Credit  string   `json:"credit,omitempty"`
	Cards   []jmCard `json:"cards"`
	Turn    string   `json:"turn,omitempty"`
	Order   []string `json:"order"`
	Moves   int      `json:"moves"`
	Pairs   int      `json:"pairs"`
	Found   int      `json:"found"`
	Streak  int      `json:"streak"`
	Won     bool     `json:"won"`
	Matched bool     `json:"matched"` // a ultima jogada achou par
}

func (g *memoria) View(_ *Room, _ *Player) any {
	v := jmView{Phase: g.phase, Mode: g.opt.Mode, Cols: g.cols, Rows: g.rows, Theme: g.opt.Theme, Credit: g.opt.Credit,
		Order: g.order, Moves: g.moves, Pairs: len(g.opt.Images), Streak: g.streak, Won: g.won}
	if g.opt.Mode == "turnos" {
		v.Turn = g.current()
	}
	for i, c := range g.cards {
		mc := jmCard{Owner: g.owner[i], Up: slices.Contains(g.up, i)}
		if g.phase == "done" || mc.Owner != "" || mc.Up {
			mc.Img, mc.Label = g.opt.Images[c].Img, g.opt.Images[c].Label
		}
		if mc.Owner != "" {
			v.Found++
		}
		v.Cards = append(v.Cards, mc)
	}
	v.Found /= 2
	v.Matched = g.streak > 0
	return v
}
