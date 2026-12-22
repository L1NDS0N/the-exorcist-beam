package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Batata Quente Silabica (issue #17): o telao mostra uma silaba e a bomba passa de
// mao em mao. Na sua vez, digite uma palavra que contenha a silaba antes do pavio
// acabar. Palavra repetida nao vale. Estourou na sua mao = perde uma vida; o ultimo
// vivo leva um bonus. Sem dicionario no agente: vale a honestidade da sala, e o
// anfitriao pode anular a ultima palavra ("nao vale").

const (
	bbBoom     = 3 * time.Second // explosao na tela antes da proxima vez
	bbWinBonus = 5
)

var bbSyllables = strings.Split("CA,MA,TA,PA,RA,LA,DE,TE,CO,ME,NE,RI,SA,VO,AR,EN,ES,IN,AN,OR,AL,ER,RE,TO,DO,NA,LI,MO,PO,BA,GA,SE,CI,TI,TR,PR,BR,CR,CH,LH,NH,AO,OS,AS,ON,UM,IS,AM,EI,OU", ",")

type bbOptions struct {
	Seconds int `json:"seconds"` // pavio por vez
	Lives   int `json:"lives"`
}

type bbWord struct {
	Who  string `json:"who"`
	Word string `json:"word"`
	OK   bool   `json:"ok"`
}

type bomba struct {
	opt      bbOptions
	phase    string // fuse | boom
	syllable string
	turn     string
	lives    map[string]int
	used     map[string]bool
	last     []bbWord // ultimas palavras (telao)
	typing   string   // o que a pessoa da vez esta digitando (ao vivo no telao)
	boomed   string   // quem perdeu a vida
}

func bombaDef() Def {
	return Def{ID: "bomba", Name: "Batata Quente Silábica", Min: 2,
		About: "Digite uma palavra com a sílaba antes de a bomba estourar na sua mão.",
		New: func(raw json.RawMessage) (Game, error) {
			o := bbOptions{Seconds: 10, Lives: 2}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds, o.Lives = min(max(o.Seconds, 5), 30), min(max(o.Lives, 1), 3)
			return &bomba{opt: o}, nil
		}}
}

func (g *bomba) Start(r *Room) {
	g.lives, g.used = map[string]int{}, map[string]bool{}
	for _, p := range r.Players() {
		g.lives[p.ID] = g.opt.Lives
	}
	g.turn = r.Players()[0].ID
	g.fuse(r, true)
}

func (g *bomba) fuse(r *Room, newSyllable bool) {
	if newSyllable || g.syllable == "" {
		g.syllable = bbSyllables[pick(len(bbSyllables))]
	}
	g.phase, g.typing, g.boomed = "fuse", "", ""
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *bomba) alive(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return g.lives[p.ID] <= 0 })
}

// pass entrega a bomba ao proximo vivo, na ordem da sala.
func (g *bomba) pass(r *Room) {
	ps := r.Players()
	i := slices.IndexFunc(ps, func(p *Player) bool { return p.ID == g.turn })
	for k := 1; k <= len(ps); k++ {
		if p := ps[(i+k+len(ps))%len(ps)]; g.lives[p.ID] > 0 {
			g.turn = p.ID
			return
		}
	}
}

// over encerra se sobrou um (ou ninguem); o ultimo vivo leva o bonus.
func (g *bomba) over(r *Room) bool {
	a := g.alive(r)
	if len(a) > 1 {
		return false
	}
	if len(a) == 1 {
		a[0].Score += bbWinBonus
	}
	r.Finish()
	return true
}

func (g *bomba) Timeout(r *Room) {
	if g.phase == "fuse" {
		g.lives[g.turn]--
		g.boomed, g.phase = g.turn, "boom"
		r.Timer(bbBoom)
		return
	}
	if g.over(r) {
		return
	}
	g.pass(r)
	g.fuse(r, true)
}

func (g *bomba) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "fuse" {
		return nil
	}
	var s string
	_ = json.Unmarshal(data, &s)
	switch kind {
	case "type": // ao vivo no telao; so da pessoa da vez
		if p.ID == g.turn {
			g.typing = tidy(s, 24)
		}
		return nil
	case "veto": // anfitriao anula a ultima palavra: quem a disse perde uma vida
		if !r.controls(p) {
			return errHostOnly
		}
		if len(g.last) == 0 || !g.last[len(g.last)-1].OK {
			return errors.New("não há palavra para anular")
		}
		w := &g.last[len(g.last)-1]
		w.OK = false
		if who := r.byID(w.Who); who != nil && who.Score > 0 {
			who.Score--
		}
		g.lives[w.Who]--
		if g.over(r) {
			return nil
		}
		if g.lives[g.turn] <= 0 {
			g.pass(r)
		}
		return nil
	case "word":
	default:
		return nil
	}
	if p.ID != g.turn {
		return errors.New("espere a bomba chegar em você")
	}
	w := fold(s)
	if len([]rune(w)) < 3 || strings.Contains(w, " ") || strings.ContainsAny(w, "0123456789") {
		return errors.New("uma palavra só, com 3 letras ou mais")
	}
	if !strings.Contains(w, strings.ToLower(g.syllable)) {
		return errors.New("a palavra precisa ter " + g.syllable)
	}
	if g.used[w] {
		return errors.New("essa já foi! tente outra")
	}
	g.used[w] = true
	p.Score++
	g.last = append(g.last, bbWord{p.ID, tidy(s, 24), true})
	if len(g.last) > 6 {
		g.last = g.last[1:]
	}
	g.pass(r)
	g.fuse(r, pick(3) == 0) // as vezes troca a silaba no meio
	return nil
}

func (g *bomba) Left(r *Room, p *Player) {
	delete(g.lives, p.ID)
	if g.over(r) {
		return
	}
	if p.ID == g.turn {
		g.turn = g.alive(r)[0].ID
		g.fuse(r, true)
	}
}

type bbView struct {
	Phase    string         `json:"phase"`
	Syllable string         `json:"syllable"`
	Turn     string         `json:"turn"`
	Lives    map[string]int `json:"lives"`
	Max      int            `json:"max"`
	Typing   string         `json:"typing,omitempty"`
	Last     []bbWord       `json:"last,omitempty"`
	Boomed   string         `json:"boomed,omitempty"`
}

func (g *bomba) View(_ *Room, _ *Player) any { // nada secreto: todos veem o mesmo
	return bbView{g.phase, g.syllable, g.turn, g.lives, g.opt.Lives, g.typing, g.last, g.boomed}
}
