package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Batata Quente de Categorias (#108): o telao mostra uma categoria e uma letra
// ("Fruta com M"). Quem segura a batata responde no celular para passar adiante. O
// pavio e secreto e sorteado a cada rodada: estourou com voce, perde uma vida.
// O celular confere a resposta no repertorio (data/decks) e manda "known"; resposta
// fora da lista passa com "?" e o anfitriao pode anular. Sem celular (revezando ou
// jogadores manuais), o anfitriao marca "respondeu" pela pessoa da vez.

const (
	bqBoom     = 4 * time.Second
	bqWinBonus = 5
)

type bqCategory struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Letters string `json:"letters"` // letras com respostas no repertorio
}

var bqDefault = []bqCategory{{"", "Animal", ""}, {"", "Fruta ou verdura", ""}, {"", "Nome de gente", ""},
	{"", "Objeto da casa", ""}, {"", "Profissão", ""}, {"", "Cidade ou país", ""}, {"", "Comida", ""}, {"", "Marca", ""}}

const bqLetters = "ABCDEFGJLMNOPRSTV" // letras faceis (sem as raras)

type bqOptions struct {
	Categories []bqCategory `json:"categories"`
	Lives      int          `json:"lives"`
	Min        int          `json:"min"` // pavio: de Min a Max segundos (secreto)
	Max        int          `json:"max"`
}

type bqAnswer struct {
	Who   string `json:"who"`
	Word  string `json:"word"`
	Known bool   `json:"known"` // esta no repertorio
	No    bool   `json:"no,omitempty"`
}

type batata struct {
	opt    bqOptions
	phase  string // fuse | boom
	cat    bqCategory
	letter string
	turn   string
	lives  map[string]int
	used   map[string]bool
	round  []bqAnswer
	boomed string
}

func batataDef() Def {
	return Def{ID: "batata", Name: "Batata Quente de Categorias", Min: 2,
		About: "Categoria e letra no telão: responda rápido e passe a batata antes de ela estourar!",
		New: func(raw json.RawMessage) (Game, error) {
			o := bqOptions{Lives: 2, Min: 15, Max: 40}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			var cats []bqCategory
			for _, c := range o.Categories[:min(len(o.Categories), 30)] {
				c.Title, c.ID = tidy(c.Title, 30), tidy(c.ID, 30)
				var ls []rune
				for _, l := range strings.ToUpper(c.Letters) {
					if l >= 'A' && l <= 'Z' && !slices.Contains(ls, l) {
						ls = append(ls, l)
					}
				}
				c.Letters = string(ls)
				if c.Title != "" {
					cats = append(cats, c)
				}
			}
			if len(cats) == 0 {
				cats = bqDefault
			}
			o.Categories = cats
			o.Lives = min(max(o.Lives, 1), 3)
			o.Min = min(max(o.Min, 8), 60)
			o.Max = min(max(o.Max, o.Min), 90)
			return &batata{opt: o}, nil
		}}
}

func (g *batata) Start(r *Room) {
	g.lives, g.used = map[string]int{}, map[string]bool{}
	for _, p := range r.Players() {
		g.lives[p.ID] = g.opt.Lives
	}
	g.turn = r.Players()[pick(len(r.Players()))].ID
	g.newRound(r)
}

func (g *batata) newRound(r *Room) {
	g.cat = g.opt.Categories[pick(len(g.opt.Categories))]
	letters := g.cat.Letters
	if len(letters) == 0 {
		letters = bqLetters
	}
	g.letter = string(letters[pick(len(letters))])
	g.phase, g.round, g.boomed, g.used = "fuse", nil, "", map[string]bool{}
	r.Timer(time.Duration(g.opt.Min+pick(g.opt.Max-g.opt.Min+1)) * time.Second)
}

func (g *batata) alive(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return g.lives[p.ID] <= 0 })
}

func (g *batata) pass(r *Room) {
	ps := r.Players()
	i := slices.IndexFunc(ps, func(p *Player) bool { return p.ID == g.turn })
	for k := 1; k <= len(ps); k++ {
		if p := ps[(i+k+len(ps))%len(ps)]; g.lives[p.ID] > 0 {
			g.turn = p.ID
			return
		}
	}
}

func (g *batata) over(r *Room) bool {
	a := g.alive(r)
	if len(a) > 1 {
		return false
	}
	if len(a) == 1 {
		a[0].Score += bqWinBonus
	}
	r.Finish()
	return true
}

func (g *batata) Timeout(r *Room) {
	if g.phase == "fuse" {
		g.lives[g.turn]--
		g.boomed, g.phase = g.turn, "boom"
		r.Timer(bqBoom)
		return
	}
	if g.over(r) {
		return
	}
	if g.lives[g.turn] <= 0 {
		g.pass(r)
	}
	g.newRound(r)
}

func (g *batata) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if g.phase != "fuse" {
		return nil
	}
	host := r.controls(p)
	switch kind {
	case "said": // sem celular: o anfitriao confirma que a pessoa da vez respondeu em voz alta
		if !host {
			return errHostOnly
		}
		g.accept(r, bqAnswer{Who: g.turn, Word: "🗣️"})
		return nil
	case "veto": // anfitriao anula a ultima resposta: a batata volta para quem respondeu
		if !host {
			return errHostOnly
		}
		i := len(g.round) - 1
		if i < 0 || g.round[i].No {
			return errors.New("não há resposta para anular")
		}
		a := &g.round[i]
		a.No = true
		delete(g.used, fold(a.Word))
		if who := r.byID(a.Who); who != nil && who.Score > 0 {
			who.Score--
		}
		if g.lives[a.Who] > 0 {
			g.turn = a.Who
		}
		return nil
	case "answer":
	default:
		return nil
	}
	if p.ID != g.turn && !host {
		return errors.New("espere a batata chegar em você")
	}
	var a struct {
		Word  string `json:"word"`
		Known bool   `json:"known"`
	}
	if json.Unmarshal(data, &a) != nil {
		return errors.New("resposta inválida")
	}
	w := fold(a.Word)
	if len([]rune(w)) < 2 {
		return errors.New("escreva a resposta")
	}
	if !strings.HasPrefix(w, strings.ToLower(g.letter)) {
		return errors.New("tem que começar com " + g.letter)
	}
	if g.used[w] {
		return errors.New("essa já foi nesta rodada!")
	}
	g.accept(r, bqAnswer{Who: g.turn, Word: tidy(a.Word, 30), Known: a.Known})
	return nil
}

func (g *batata) accept(r *Room, a bqAnswer) {
	if a.Word != "🗣️" {
		g.used[fold(a.Word)] = true
	}
	if who := r.byID(a.Who); who != nil {
		who.Score++
	}
	g.round = append(g.round, a)
	if len(g.round) > 8 {
		g.round = g.round[1:]
	}
	g.pass(r)
}

func (g *batata) Left(r *Room, p *Player) {
	delete(g.lives, p.ID)
	if g.over(r) {
		return
	}
	if p.ID == g.turn {
		g.turn = g.alive(r)[0].ID
	}
}

type bqView struct {
	Phase    string         `json:"phase"`
	Category string         `json:"category"`
	Deck     string         `json:"deck,omitempty"` // id do baralho, para o celular conferir
	Letter   string         `json:"letter"`
	Turn     string         `json:"turn"`
	Lives    map[string]int `json:"lives"`
	Max      int            `json:"max"`
	Round    []bqAnswer     `json:"round,omitempty"`
	Boomed   string         `json:"boomed,omitempty"`
}

func (g *batata) View(_ *Room, _ *Player) any { // nada secreto (o pavio fica so no agente)
	return bqView{g.phase, g.cat.Title, g.cat.ID, g.letter, g.turn, g.lives, g.opt.Lives, g.round, g.boomed}
}

// SecretClock: o pavio nao aparece em lugar nenhum (so no boom o relogio e publico).
func (g *batata) SecretClock() bool { return g.phase == "fuse" }
