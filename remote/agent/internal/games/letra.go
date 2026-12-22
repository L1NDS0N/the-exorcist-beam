package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Uma Letra Por Vez (issue #108): na sua vez, acrescente uma letra ao fim do pedaco de
// palavra. Quem fechar uma palavra de verdade (4+ letras) ou nao conseguir continuar
// perde uma vida. Desconfiou que a pessoa anterior esta blefando? Desafie: ela tem de
// escrever a palavra que tinha em mente.
//
// Sem dicionario no agente: o navegador do anfitriao confere (lista da Bomba em
// data/decks + Dicionario Aberto) e manda o veredito; o anfitriao pode decidir na mao.

const (
	ltLost      = 4 * time.Second
	ltChallenge = 40 * time.Second
	ltJudge     = 30 * time.Second
	ltMin       = 4
	ltWinBonus  = 3
)

type ltOptions struct {
	Seconds int `json:"seconds"`
	Lives   int `json:"lives"`
}

type letra struct {
	opt      ltOptions
	phase    string // play | challenge | judge | lost
	frag     string // so letras A-Z
	turn     string
	lastBy   string // quem pos a ultima letra
	lives    map[string]int
	who      string // desafiado
	by       string // quem desafiou
	word     string // palavra que o desafiado escreveu
	loser    string
	reason   string
	history  []string // palavras das rodadas
}

func letraDef() Def {
	return Def{ID: "letra", Name: "Uma Letra Por Vez", Min: 2,
		About: "Cada um põe uma letra; quem fechar uma palavra ou travar perde uma vida.",
		New: func(raw json.RawMessage) (Game, error) {
			o := ltOptions{Seconds: 20, Lives: 2}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds, o.Lives = min(max(o.Seconds, 8), 60), min(max(o.Lives, 1), 3)
			return &letra{opt: o}, nil
		}}
}

func (g *letra) Start(r *Room) {
	g.lives = map[string]int{}
	for _, p := range r.Players() {
		g.lives[p.ID] = g.opt.Lives
	}
	g.round(r, r.Players()[0].ID)
}

func (g *letra) round(r *Room, first string) {
	g.phase, g.frag, g.lastBy, g.who, g.by, g.word, g.loser, g.reason = "play", "", "", "", "", "", "", ""
	g.turn = first
	if g.lives[first] <= 0 {
		g.pass(r)
	}
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *letra) alive(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return g.lives[p.ID] <= 0 })
}

func (g *letra) pass(r *Room) {
	ps := r.Players()
	i := slices.IndexFunc(ps, func(p *Player) bool { return p.ID == g.turn })
	for k := 1; k <= len(ps); k++ {
		if p := ps[(i+k+len(ps))%len(ps)]; g.lives[p.ID] > 0 {
			g.turn = p.ID
			return
		}
	}
}

// lose tira uma vida de id; os outros vivos ganham um ponto.
func (g *letra) lose(r *Room, id, reason string) {
	g.lives[id]--
	for _, p := range g.alive(r) {
		if p.ID != id {
			p.Score++
		}
	}
	if w := strings.ToLower(g.word); w != "" {
		g.history = append(g.history, w)
	} else if g.frag != "" {
		g.history = append(g.history, strings.ToLower(g.frag))
	}
	if len(g.history) > 8 {
		g.history = g.history[1:]
	}
	g.loser, g.reason, g.phase = id, reason, "lost"
	r.Timer(ltLost)
}

func (g *letra) over(r *Room) bool {
	a := g.alive(r)
	if len(a) > 1 {
		return false
	}
	if len(a) == 1 {
		a[0].Score += ltWinBonus
	}
	r.Finish()
	return true
}

func (g *letra) Timeout(r *Room) {
	switch g.phase {
	case "play":
		g.lose(r, g.turn, "travou")
	case "challenge":
		g.lose(r, g.who, "não mostrou a palavra")
	case "judge": // ninguem decidiu: vale a palavra
		g.lose(r, g.by, "desafiou e a palavra existia")
	case "lost":
		if g.over(r) {
			return
		}
		g.round(r, g.loser)
	}
}

// onlyLetters: maiusculas sem acento; "" se tiver algo que nao e letra.
func onlyLetters(s string) string {
	s = strings.ToUpper(fold(s))
	if s == "" || strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return ""
	}
	return s
}

func (g *letra) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	var s string
	_ = json.Unmarshal(data, &s)
	switch kind {
	case "letter":
		if g.phase != "play" || p.ID != g.turn {
			return nil
		}
		l := onlyLetters(s)
		if len(l) != 1 {
			return errors.New("uma letra só")
		}
		g.frag += l
		g.lastBy = p.ID
		g.pass(r)
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	case "giveup": // na vez: "nao consigo continuar"
		if g.phase == "play" && p.ID == g.turn {
			g.lose(r, p.ID, "desistiu")
		}
	case "challenge": // na vez: "voce tem uma palavra em mente?"
		if g.phase != "play" || p.ID != g.turn || g.lastBy == "" || g.lastBy == p.ID {
			return nil
		}
		g.phase, g.who, g.by, g.word = "challenge", g.lastBy, p.ID, ""
		r.Timer(ltChallenge)
	case "word": // o desafiado mostra a palavra
		if g.phase != "challenge" || p.ID != g.who {
			return nil
		}
		w := onlyLetters(s)
		if len(w) <= len(g.frag) || !strings.HasPrefix(w, g.frag) {
			return errors.New("a palavra tem de começar com " + g.frag + " e ser mais comprida")
		}
		g.word, g.phase = tidy(s, 30), "judge"
		r.Timer(ltJudge)
	case "complete": // anfitriao (ou o navegador dele): o pedaco ja e uma palavra
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "play" || g.lastBy == "" || len(g.frag) < ltMin || s != "" && onlyLetters(s) != g.frag {
			return nil
		}
		g.lose(r, g.lastBy, "fechou a palavra "+g.frag)
	case "judge": // veredito do desafio: true = a palavra existe
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "judge" {
			return nil
		}
		var v struct {
			OK   bool   `json:"ok"`
			Word string `json:"word"`
		}
		if json.Unmarshal(data, &v) != nil || v.Word != "" && v.Word != g.word {
			return nil
		}
		if v.OK {
			g.lose(r, g.by, "desafiou e a palavra existia")
		} else {
			g.lose(r, g.who, "blefou")
		}
	}
	return nil
}

func (g *letra) Left(r *Room, p *Player) {
	delete(g.lives, p.ID)
	if g.over(r) {
		return
	}
	if g.phase == "lost" {
		return
	}
	if p.ID == g.who || p.ID == g.by || p.ID == g.turn {
		g.round(r, g.alive(r)[0].ID)
	}
}

type ltView struct {
	Phase   string         `json:"phase"`
	Frag    string         `json:"frag"`
	Turn    string         `json:"turn"`
	LastBy  string         `json:"lastBy,omitempty"`
	Lives   map[string]int `json:"lives"`
	Max     int            `json:"max"`
	Min     int            `json:"min"`
	Who     string         `json:"who,omitempty"`
	By      string         `json:"by,omitempty"`
	Word    string         `json:"word,omitempty"`
	Loser   string         `json:"loser,omitempty"`
	Reason  string         `json:"reason,omitempty"`
	History []string       `json:"history,omitempty"`
}

func (g *letra) View(_ *Room, _ *Player) any {
	return ltView{g.phase, g.frag, g.turn, g.lastBy, g.lives, g.opt.Lives, ltMin, g.who, g.by, g.word, g.loser, g.reason, g.history}
}
