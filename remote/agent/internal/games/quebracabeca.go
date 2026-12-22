package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Quebra-cabeca Revelado (#108, invencao da familia): a imagem fica atras de uma
// capa de pecas de quebra-cabeca no telao e as pecas somem aos poucos. Modos:
//   - celular: todos digitam palpites; o primeiro a acertar leva os pontos (mais
//     pontos com menos pecas abertas).
//   - dealer: o anfitriao ve a imagem inteira e o nome no celular e marca quem
//     acertou falando em voz alta (ninguem mais precisa de celular; da para
//     cadastrar nomes de quem joga sem celular).
// Em qualquer modo o anfitriao pode aceitar um palpite que a checagem automatica
// recusou ("a minha devia valer") ou dar o ponto a quem chegou mais perto (#104).

const (
	qcReveal  = 6 * time.Second
	qcGuesses = 40 // palpites guardados por rodada
)

type qcItem struct {
	Img     string   `json:"img"`
	Name    string   `json:"name"`
	Answers []string `json:"answers"` // outros nomes aceitos
	Cat     string   `json:"cat"`
	Credit  string   `json:"credit"`
}

type qcOptions struct {
	Mode    string   `json:"mode"`    // celular | dealer
	Seconds int      `json:"seconds"` // ate abrir a imagem inteira
	Pieces  string   `json:"pieces"`  // 4x3 | 6x4 | 8x6
	Offline []string `json:"offline"` // nomes de quem joga sem celular (dealer)
	Items   []qcItem `json:"items"`   // uma por rodada, do navegador de quem cria
}

type qcGuess struct {
	Who   string `json:"who"`
	Text  string `json:"text"`
	Open  int    `json:"open"`  // pecas abertas quando chutou
	Close bool   `json:"close"` // quase: ajuda o anfitriao a decidir
}

type quebracabeca struct {
	opt     qcOptions
	cols    int
	rows    int
	round   int
	phase   string // play | reveal
	order   []int  // ordem em que as pecas somem
	open    int
	answers []string // compactas
	guesses []qcGuess
	winner  string
	points  int
	offline []int // pontos de quem joga sem celular
}

func quebracabecaDef() Def {
	return Def{ID: "quebracabeca", Name: "Quebra-cabeça Revelado", Min: 1,
		About: "Uma imagem escondida atrás de peças que somem aos poucos. Adivinhe o que é antes de todo mundo: quanto menos peças abertas, mais pontos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := qcOptions{Mode: "celular", Seconds: 60, Pieces: "6x4"}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			g := &quebracabeca{opt: o}
			if o.Mode != "dealer" {
				g.opt.Mode = "celular"
			}
			switch o.Pieces {
			case "4x3":
				g.cols, g.rows = 4, 3
			case "8x6":
				g.cols, g.rows = 8, 6
			default:
				g.opt.Pieces, g.cols, g.rows = "6x4", 6, 4
			}
			g.opt.Seconds = min(max(o.Seconds, 20), 300)
			g.opt.Offline = nil
			for _, n := range o.Offline {
				if n = tidy(n, 16); n != "" && len(g.opt.Offline) < MaxPlayers && !slices.Contains(g.opt.Offline, n) {
					g.opt.Offline = append(g.opt.Offline, n)
				}
			}
			g.offline = make([]int, len(g.opt.Offline))
			g.opt.Items = nil
			for _, it := range o.Items {
				it.Name, it.Cat, it.Credit = tidy(it.Name, 60), tidy(it.Cat, 30), tidy(it.Credit, 200)
				if !GameImageOK(it.Img) || compact(it.Name) == "" || len(g.opt.Items) >= 30 {
					continue
				}
				alt := []string{}
				for _, a := range it.Answers {
					if a = tidy(a, 60); compact(a) != "" && len(alt) < 10 {
						alt = append(alt, a)
					}
				}
				it.Answers = alt
				g.opt.Items = append(g.opt.Items, it)
			}
			if len(g.opt.Items) == 0 {
				return nil, errors.New("nenhuma imagem para jogar; escolha outra categoria")
			}
			return g, nil
		}}
}

func (g *quebracabeca) Start(r *Room) { g.next(r) }

func (g *quebracabeca) item() qcItem { return g.opt.Items[g.round-1] }

func (g *quebracabeca) step() time.Duration {
	return time.Duration(g.opt.Seconds) * time.Second / time.Duration(g.cols*g.rows)
}

func (g *quebracabeca) next(r *Room) {
	if g.round >= len(g.opt.Items) {
		r.Finish()
		return
	}
	g.round++
	n := g.cols * g.rows
	g.order = make([]int, n)
	for i := range n {
		g.order[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := pick(i + 1)
		g.order[i], g.order[j] = g.order[j], g.order[i]
	}
	it := g.item()
	g.answers = []string{compact(it.Name)}
	for _, a := range it.Answers {
		g.answers = append(g.answers, compact(a))
	}
	g.phase, g.open, g.guesses, g.winner, g.points = "play", 1, nil, "", 0
	r.Timer(g.step())
}

func (g *quebracabeca) Timeout(r *Room) {
	if g.phase == "reveal" {
		g.next(r)
		return
	}
	g.open++
	if g.open >= g.cols*g.rows {
		g.reveal(r)
		return
	}
	r.Timer(g.step())
}

func (g *quebracabeca) reveal(r *Room) {
	g.phase, g.open = "reveal", g.cols*g.rows
	r.Timer(qcReveal)
}

// worth: 3 a 13 pontos, conforme as pecas ainda fechadas.
func (g *quebracabeca) worth(open int) int {
	n := g.cols * g.rows
	return 3 + 10*(n-open)/n
}

// check: certo (igual sem acento, ou um erro de digitacao em nome comprido) e quase.
func (g *quebracabeca) check(s string) (ok, close bool) {
	w := compact(s)
	if w == "" {
		return false, false
	}
	for _, a := range g.answers {
		d := editDistance(w, a)
		if d == 0 || d == 1 && len([]rune(a)) >= 6 {
			return true, true
		}
		if d <= max(2, len([]rune(a))/3) || len(w) >= 4 && (strings.Contains(a, w) || strings.Contains(w, a)) {
			close = true
		}
	}
	return false, close
}

// editDistance: Levenshtein por runa.
func editDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	prev := make([]int, len(y)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(x); i++ {
		cur := make([]int, len(y)+1)
		cur[0] = i
		for j := 1; j <= len(y); j++ {
			c := 1
			if x[i-1] == y[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev = cur
	}
	return prev[len(y)]
}

// award da os pontos a who ("off:N" = jogador sem celular).
func (g *quebracabeca) award(r *Room, who string, pts int) error {
	if strings.HasPrefix(who, "off:") {
		i := -1
		for k := range g.opt.Offline {
			if who == "off:"+strconv.Itoa(k) {
				i = k
			}
		}
		if i < 0 {
			return errors.New("jogador não encontrado")
		}
		g.offline[i] += pts
	} else if p := r.byID(who); p != nil {
		p.Score += pts
	} else {
		return errors.New("essa pessoa saiu da sala")
	}
	g.winner, g.points = who, pts
	return nil
}

func (g *quebracabeca) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	host := r.controls(p)
	switch kind {
	case "guess":
		if g.phase != "play" || g.opt.Mode != "celular" {
			return nil
		}
		var s string
		if json.Unmarshal(data, &s) != nil || compact(s) == "" {
			return nil
		}
		s = tidy(s, 60)
		if slices.ContainsFunc(g.guesses, func(x qcGuess) bool { return x.Who == p.ID && compact(x.Text) == compact(s) }) {
			return errors.New("você já tentou isso")
		}
		ok, close := g.check(s)
		if len(g.guesses) < qcGuesses {
			g.guesses = append(g.guesses, qcGuess{Who: p.ID, Text: s, Open: g.open, Close: close})
		}
		if !ok {
			if close {
				return errors.New("quase! tente de novo")
			}
			return errors.New("não é isso… tente de novo")
		}
		_ = g.award(r, p.ID, g.worth(g.open))
		g.reveal(r)
	case "accept": // anfitriao aceita o palpite i (contestacao) ou da a quem chegou mais perto
		if !host || g.winner != "" {
			return nil
		}
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.guesses) {
			return nil
		}
		gs := g.guesses[i]
		pts := g.worth(gs.Open)
		if g.phase == "reveal" {
			pts = max(pts/2, 2) // ninguem acertou: mais perto leva metade
		}
		if err := g.award(r, gs.Who, pts); err != nil {
			return err
		}
		if g.phase == "play" {
			g.reveal(r)
		}
	case "mark": // dealer: marca quem acertou (id de jogador ou "off:N")
		if !host || g.winner != "" {
			return nil
		}
		var who string
		if json.Unmarshal(data, &who) != nil {
			return nil
		}
		pts := g.worth(g.open)
		if g.phase == "reveal" {
			pts = max(pts/2, 2)
		}
		if err := g.award(r, who, pts); err != nil {
			return err
		}
		if g.phase == "play" {
			g.reveal(r)
		}
	case "skip": // anfitriao abre tudo (ninguem vai acertar) ou passa para a proxima
		if !host {
			return nil
		}
		if g.phase == "play" {
			g.reveal(r)
		} else {
			g.next(r)
		}
	}
	return nil
}

func (g *quebracabeca) Left(r *Room, _ *Player) {
	if len(r.Players()) < 1 {
		r.Finish()
	}
}

type qcOff struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type qcView struct {
	Phase   string    `json:"phase"`
	Mode    string    `json:"mode"`
	Round   int       `json:"round"`
	Total   int       `json:"total"`
	Cols    int       `json:"cols"`
	Rows    int       `json:"rows"`
	Open    []int     `json:"open"` // pecas ja abertas
	Img     string    `json:"img,omitempty"`
	Cat     string    `json:"cat"`
	Name    string    `json:"name,omitempty"` // na revelacao (e para o dealer)
	Credit  string    `json:"credit,omitempty"`
	Worth   int       `json:"worth"`
	Winner  string    `json:"winner,omitempty"`
	Points  int       `json:"points"`
	Guesses []qcGuess `json:"guesses"`
	Offline []qcOff   `json:"offline"`
	Dealer  bool      `json:"dealer"` // quem ve e o anfitriao
}

func (g *quebracabeca) View(r *Room, p *Player) any {
	it := g.item()
	v := qcView{Phase: g.phase, Mode: g.opt.Mode, Round: g.round, Total: len(g.opt.Items), Cols: g.cols, Rows: g.rows,
		Open: g.order[:g.open], Cat: it.Cat, Worth: g.worth(g.open), Winner: g.winner, Points: g.points,
		Guesses: []qcGuess{}, Offline: []qcOff{}}
	for i, n := range g.opt.Offline {
		v.Offline = append(v.Offline, qcOff{"off:" + strconv.Itoa(i), n, g.offline[i]})
	}
	host := p != nil && r.controls(p)
	reveal := g.phase == "reveal"
	if p == nil || reveal || host && g.opt.Mode == "dealer" {
		v.Img = it.Img // o telao precisa da imagem; celulares de jogadores nao
	}
	if reveal || host && g.opt.Mode == "dealer" {
		v.Name, v.Credit = it.Name, it.Credit
	}
	if p == nil && reveal {
		v.Credit = it.Credit
	}
	v.Dealer = host
	for _, gs := range g.guesses {
		// palpites dos outros so aparecem para o anfitriao (decidir) e na revelacao
		if reveal || host || p != nil && gs.Who == p.ID {
			v.Guesses = append(v.Guesses, gs)
		}
	}
	return v
}
