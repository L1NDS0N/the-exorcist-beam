package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Rabisca e Chuta: um desenha a palavra secreta no celular e os tracos aparecem ao
// vivo no telao; os outros chutam digitando. Quanto mais cedo o acerto, mais pontos;
// quem desenha ganha 1 ponto por acerto. A vez de desenhar passa em rodizio.
// A IA nao desenha (perde a vez), mas chuta.

const (
	rbReveal = 6 * time.Second
	rbSkips  = 2 // trocas de palavra antes do primeiro traco
	rbWait   = time.Second
	rbShown  = 6 // palpites errados mostrados
)

type rbOptions struct {
	Laps    int    `json:"laps"`
	Seconds int    `json:"seconds"`
	Level   string `json:"level"` // facil | medio | dificil | "" = misturado
	// Cards: sorteio do repertorio estatico feito pelo navegador do anfitriao (#90).
	Cards []webCard `json:"cards,omitempty"`
}

type rabisco struct {
	opt     rbOptions
	pool    []card
	phase   string // draw | reveal
	lap     int
	queue   []string
	drawer  string
	card    card
	started time.Time
	strokes []Stroke
	skips   int
	guesses []msGuess
	last    map[string]time.Time
	right   []string // quem acertou, em ordem
	gained  map[string]int
}

func rabiscoDef() Def {
	return Def{ID: "rabisco", Name: "Rabisca e Chuta", Min: 2,
		About: "Um desenha a palavra secreta no celular e o rabisco aparece ao vivo no telão; quem chutar certo primeiro leva mais pontos.",
		New: func(raw json.RawMessage) (Game, error) {
			o := rbOptions{Laps: 1, Seconds: 80, Level: "facil"}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Laps, o.Seconds = min(max(o.Laps, 1), 3), min(max(o.Seconds, 40), 150)
			if _, ok := levels[o.Level]; !ok {
				o.Level = ""
			}
			g := &rabisco{opt: o, pool: cards("", o.Level)}
			if p := webPool(o.Cards, 30); p != nil {
				g.pool = p
			}
			return g, nil
		}}
}

func (g *rabisco) Start(r *Room) { g.nextDrawer(r) }

func (g *rabisco) nextDrawer(r *Room) {
	for {
		for len(g.queue) > 0 {
			id := g.queue[0]
			g.queue = g.queue[1:]
			if p := r.byID(id); p != nil && p.online() && !p.AI {
				g.drawer, g.skips = id, rbSkips
				g.newWord(r)
				return
			}
		}
		if g.lap >= g.opt.Laps {
			r.Finish()
			return
		}
		g.lap++
		for _, p := range r.Players() {
			g.queue = append(g.queue, p.ID)
		}
		if !slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.online() && !p.AI }) {
			r.Finish()
			return
		}
	}
}

func (g *rabisco) newWord(r *Room) {
	g.card = r.DrawUpTo(g.pool, rampLevel(g.opt.Level, g.lap-1, g.opt.Laps))
	g.phase, g.strokes, g.guesses, g.right, g.gained = "draw", nil, nil, nil, map[string]int{}
	g.last = map[string]time.Time{}
	g.started = r.m.now()
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *rabisco) reveal(r *Room) {
	g.phase = "reveal"
	r.Timer(rbReveal)
}

func (g *rabisco) Timeout(r *Room) {
	if g.phase == "reveal" {
		g.nextDrawer(r)
		return
	}
	g.reveal(r)
}

// worth: de 10 (logo no comeco) a 2 (no fim do tempo); quem acerta depois do primeiro perde 1.
func (g *rabisco) worth(r *Room) int {
	total := time.Duration(g.opt.Seconds) * time.Second
	left := max(total-r.m.now().Sub(g.started), 0)
	return max(2, 2+int(8*left/total)-len(g.right))
}

// guessers: quem ainda pode chutar (online, nao desenha, nao acertou).
func (g *rabisco) pending(r *Room) int {
	n := 0
	for _, p := range r.Players() {
		if p.online() && p.ID != g.drawer && !slices.Contains(g.right, p.ID) {
			n++
		}
	}
	return n
}

func (g *rabisco) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind == "skip" && g.phase == "reveal" && r.controls(p) {
		g.nextDrawer(r)
		return nil
	}
	if g.phase != "draw" {
		return nil // chegou tarde
	}
	drawer := p.ID == g.drawer
	if kind != "guess" && kind != "skip" && !drawer {
		return errors.New("só quem desenha mexe no quadro")
	}
	switch kind {
	case "line": // traco novo ou pedaco do traco atual (o celular manda a cada ~200 ms)
		var s struct {
			Stroke
			New bool `json:"new"`
		}
		if json.Unmarshal(data, &s) != nil || s.Stroke.clean() != nil {
			return errSketch
		}
		if sketchPoints(g.strokes)+len(s.P)/2 > sketchMaxPoints {
			return errors.New("o quadro encheu; apague algo")
		}
		if s.New || len(g.strokes) == 0 {
			if len(g.strokes) >= sketchMaxStrokes {
				return errors.New("o quadro encheu; apague algo")
			}
			g.strokes = append(g.strokes, s.Stroke)
		} else {
			last := &g.strokes[len(g.strokes)-1]
			last.P = append(last.P, s.P...)
		}
	case "undo":
		if len(g.strokes) > 0 {
			g.strokes = g.strokes[:len(g.strokes)-1]
		}
	case "clear":
		g.strokes = nil
	case "skip": // antes de desenhar troca a palavra; depois, desiste
		if !drawer && !r.controls(p) {
			return errors.New("só quem desenha pula a palavra")
		}
		if drawer && g.skips > 0 && len(g.strokes) == 0 && len(g.right) == 0 {
			g.skips--
			g.newWord(r)
			return nil
		}
		g.reveal(r)
	case "guess":
		if drawer {
			return errors.New("quem desenha não chuta")
		}
		if slices.Contains(g.right, p.ID) {
			return errors.New("você já acertou")
		}
		var text string
		_ = json.Unmarshal(data, &text)
		if text = tidy(text, 30); text == "" {
			return nil
		}
		now := r.m.now()
		if now.Sub(g.last[p.ID]) < rbWait {
			return errors.New("um palpite por segundo")
		}
		g.last[p.ID] = now
		if !sameWord(text, g.card.Word) {
			g.guesses = append(g.guesses, msGuess{p.ID, text})
			g.guesses = g.guesses[max(0, len(g.guesses)-rbShown):]
			return nil
		}
		pts := g.worth(r)
		g.right = append(g.right, p.ID)
		g.gained[p.ID] += pts
		g.gained[g.drawer]++
		p.Score += pts
		if d := r.byID(g.drawer); d != nil {
			d.Score++
		}
		if g.pending(r) == 0 {
			g.reveal(r)
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *rabisco) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if g.phase != "draw" {
		return
	}
	if p.ID == g.drawer {
		g.reveal(r)
	} else if len(g.right) > 0 && g.pending(r) == 0 {
		g.reveal(r)
	}
}

// mask: "_ _ _ _" com espacos e hifens no lugar, para saber o tamanho da palavra.
func mask(w string) string {
	var b strings.Builder
	for i, c := range []rune(w) {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch {
		case unicode.IsLetter(c):
			b.WriteByte('_')
		case c == ' ':
			b.WriteByte(' ')
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

type rbView struct {
	Phase   string         `json:"phase"`
	Lap     int            `json:"lap"`
	Laps    int            `json:"laps"`
	Drawer  string         `json:"drawer"`
	Theme   string         `json:"theme,omitempty"`
	Mask    string         `json:"mask"`
	Word    string         `json:"word,omitempty"` // quem desenha (e todos, ao revelar)
	Strokes []Stroke       `json:"strokes,omitempty"`
	Guesses []msGuess      `json:"guesses,omitempty"`
	Right   []string       `json:"right"`
	Worth   int            `json:"worth"`
	Skips   int            `json:"skips"`
	Gained  map[string]int `json:"gained,omitempty"`
}

func (g *rabisco) View(r *Room, p *Player) any {
	v := rbView{Phase: g.phase, Lap: g.lap, Laps: g.opt.Laps, Drawer: g.drawer, Theme: g.card.Theme, Mask: mask(g.card.Word),
		Guesses: g.guesses, Right: slices.Clone(g.right), Skips: g.skips}
	if v.Right == nil {
		v.Right = []string{}
	}
	if g.phase == "draw" {
		v.Worth = g.worth(r)
	} else {
		v.Gained = g.gained
	}
	if g.phase == "reveal" || p != nil && (p.ID == g.drawer || slices.Contains(g.right, p.ID)) {
		v.Word = strings.ToUpper(g.card.Word)
	}
	// O desenho vai ao telao e a quem desenha; quem chuta olha o telao (economiza rede).
	if p == nil || p.ID == g.drawer || g.phase == "reveal" {
		v.Strokes = g.strokes
	}
	return v
}
