package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Mentira Convincente: cada rodada tem um tipo.
//   - palavra: uma palavra rara de verdade; cada um inventa uma definicao falsa; no
//     telao aparecem as falsas e a verdadeira, embaralhadas; quem acha a verdadeira
//     ganha 2 e cada voto que a sua falsa enganou vale 1.
//   - fato: um tema; cada um inventa um fato curioso falso; mistura com o verdadeiro.
//   - manchete / engracada: completar a manchete ou responder a pergunta; a sala vota
//     na mais engracada (1 ponto por voto recebido).
//   - verdades: cada um escreve 3 frases sobre si, uma delas mentira; a sala tenta
//     achar a mentira de cada pessoa.
// O anfitriao pode juntar respostas quase iguais e recusar as que copiaram a
// verdadeira (os votos da rodada recomecam).

const (
	mtVoteFor   = 45 * time.Second
	mtRevealFor = 9 * time.Second
	mtMaxText   = 140
)

var mtKinds = []string{"palavra", "fato", "manchete", "engracada", "verdades"}

// mtItem vem do repertorio (data/mentira) pelo navegador de quem cria, ou da reserva abaixo.
type mtItem struct {
	Kind string `json:"kind"`
	Q    string `json:"q"`           // palavra, tema, inicio da manchete ou pergunta
	A    string `json:"a,omitempty"` // definicao / fato verdadeiro
}

var mtReserve = []mtItem{
	{"palavra", "nefelibata", "Pessoa que vive nas nuvens; sonhadora, distraída."},
	{"palavra", "arrebol", "Cor avermelhada do céu ao nascer ou ao pôr do sol."},
	{"palavra", "pachorra", "Lentidão, calma exagerada."},
	{"palavra", "defenestrar", "Atirar alguém ou algo pela janela."},
	{"palavra", "quiproquó", "Confusão de uma coisa ou pessoa por outra; mal-entendido."},
	{"palavra", "gárrulo", "Que fala muito; tagarela."},
	{"fato", "Animais", "O polvo tem três corações."},
	{"fato", "Animais", "Borboletas sentem o gosto com os pés."},
	{"fato", "Espaço", "Em Vênus, um dia dura mais do que um ano."},
	{"fato", "Comida", "O mel não estraga: acharam mel comestível em tumbas do Egito antigo."},
	{"manchete", "URGENTE: vovó é flagrada às 3 da manhã", ""},
	{"manchete", "Cachorro é eleito síndico do prédio e promete", ""},
	{"manchete", "Tio do pavê lança livro sobre", ""},
	{"engracada", "O pior presente de amigo secreto seria...", ""},
	{"engracada", "Um superpoder totalmente inútil", ""},
	{"engracada", "O que o gato pensa quando a gente sai de casa?", ""},
}

type mtOptions struct {
	Rounds  int      `json:"rounds"`
	Seconds int      `json:"seconds"`
	Kinds   []string `json:"kinds"`
	Items   []mtItem `json:"items,omitempty"`
}

type mtEntry struct {
	text    string
	authors []string
	real    bool // a verdadeira (palavra/fato) ou a mentira (verdades)
	votes   int
}

type mtFacts struct {
	Facts []string `json:"facts"`
	Lie   int      `json:"lie"`
}

type mentira struct {
	opt      mtOptions
	pool     map[string][]mtItem
	used     map[string]bool
	phase    string // write | vote | reveal
	round    int
	kind     string
	item     mtItem
	written  map[string]string   // palavra/fato/manchete/engracada
	facts    map[string]*mtFacts // verdades
	subjects []string            // verdades: ordem de quem e a vez
	subject  int
	order    []*mtEntry
	voted    map[string]int
	gained   map[string]int
	rejected int
}

func mentiraDef() Def {
	return Def{ID: "mentira", Name: "Mentira Convincente", Min: 3,
		About: "Invente a definição falsa mais convincente, ache a verdadeira e engane a família. Tem também 2 verdades e 1 mentira, manchetes e respostas engraçadas.",
		New: func(raw json.RawMessage) (Game, error) {
			o := mtOptions{Rounds: 6, Seconds: 75}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds, o.Seconds = min(max(o.Rounds, 1), 15), min(max(o.Seconds, 30), 240)
			o.Kinds = slices.DeleteFunc(slices.Compact(o.Kinds), func(k string) bool { return !slices.Contains(mtKinds, k) })
			if len(o.Kinds) == 0 {
				o.Kinds = []string{"palavra"}
			}
			g := &mentira{opt: o, pool: map[string][]mtItem{}, used: map[string]bool{}}
			add := func(it mtItem) {
				it.Q, it.A = tidy(it.Q, 120), tidy(it.A, mtMaxText)
				if it.Q == "" || !slices.Contains(mtKinds, it.Kind) || (it.Kind == "palavra" || it.Kind == "fato") && it.A == "" {
					return
				}
				g.pool[it.Kind] = append(g.pool[it.Kind], it)
			}
			for i, it := range o.Items {
				if i < 600 {
					add(it)
				}
			}
			for _, it := range mtReserve {
				if len(g.pool[it.Kind]) == 0 || !slices.ContainsFunc(o.Items, func(x mtItem) bool { return x.Kind == it.Kind }) {
					add(it)
				}
			}
			g.opt.Items = nil
			return g, nil
		}}
}

func (g *mentira) Start(r *Room) { g.next(r) }

func (g *mentira) online(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return !p.online() })
}

func (g *mentira) next(r *Room) {
	if g.phase == "reveal" && g.kind == "verdades" && g.subject+1 < len(g.subjects) {
		g.subject++
		g.toLie(r)
		return
	}
	if g.round >= g.opt.Rounds {
		r.Finish()
		return
	}
	g.kind = g.opt.Kinds[g.round%len(g.opt.Kinds)]
	g.round++
	g.item = mtItem{Kind: g.kind}
	if g.kind != "verdades" {
		list := g.pool[g.kind]
		left := slices.DeleteFunc(slices.Clone(list), func(it mtItem) bool { return g.used[it.Kind+"|"+it.Q] })
		if len(left) == 0 {
			for _, it := range list {
				delete(g.used, it.Kind+"|"+it.Q)
			}
			left = list
		}
		g.item = left[pick(len(left))]
		g.used[g.item.Kind+"|"+g.item.Q] = true
	}
	g.phase, g.written, g.facts, g.subjects, g.subject = "write", map[string]string{}, map[string]*mtFacts{}, nil, 0
	g.order, g.voted, g.gained, g.rejected = nil, map[string]int{}, map[string]int{}, 0
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *mentira) shuffle() {
	for i := len(g.order) - 1; i > 0; i-- {
		j := pick(i + 1)
		g.order[i], g.order[j] = g.order[j], g.order[i]
	}
}

func (g *mentira) hasReal() bool { return g.kind == "palavra" || g.kind == "fato" }

func (g *mentira) toVote(r *Room) {
	if g.kind == "verdades" {
		for id := range g.facts {
			g.subjects = append(g.subjects, id)
		}
		slices.Sort(g.subjects)
		if len(g.subjects) == 0 {
			g.phase = "reveal"
			r.Timer(mtRevealFor)
			return
		}
		g.toLie(r)
		return
	}
	ids := make([]string, 0, len(g.written))
	for id := range g.written {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		g.order = append(g.order, &mtEntry{text: g.written[id], authors: []string{id}})
	}
	if g.hasReal() {
		g.order = append(g.order, &mtEntry{text: g.item.A, real: true})
	}
	g.shuffle()
	fakes := len(ids)
	if fakes == 0 || !g.hasReal() && fakes < 2 {
		g.reveal(r)
		return
	}
	g.phase = "vote"
	r.Timer(mtVoteFor)
}

// toLie mostra as 3 frases de quem e a vez (verdades).
func (g *mentira) toLie(r *Room) {
	id := g.subjects[g.subject]
	f := g.facts[id]
	g.order, g.voted = nil, map[string]int{}
	for i, t := range f.Facts {
		g.order = append(g.order, &mtEntry{text: t, authors: []string{id}, real: i == f.Lie})
	}
	g.shuffle()
	g.phase = "vote"
	r.Timer(mtVoteFor)
}

func (g *mentira) give(r *Room, id string, n int) {
	if p := r.byID(id); p != nil && n > 0 {
		p.Score += n
		g.gained[id] += n
	}
}

func (g *mentira) reveal(r *Room) {
	g.phase = "reveal"
	for voter, i := range g.voted {
		e := g.order[i]
		switch g.kind {
		case "verdades":
			if e.real {
				g.give(r, voter, 1)
			} else {
				g.give(r, e.authors[0], 1)
			}
		case "palavra", "fato":
			if e.real {
				g.give(r, voter, 2)
			}
			for _, a := range e.authors {
				g.give(r, a, 1)
			}
		default:
			for _, a := range e.authors {
				g.give(r, a, 1)
			}
		}
	}
	r.Timer(mtRevealFor)
}

func (g *mentira) Timeout(r *Room) {
	switch g.phase {
	case "write":
		g.toVote(r)
	case "vote":
		g.reveal(r)
	default:
		g.next(r)
	}
}

func (g *mentira) canVote(p *Player) bool {
	if g.kind == "verdades" {
		return g.subjects[g.subject] != p.ID
	}
	return slices.ContainsFunc(g.order, func(e *mtEntry) bool { return !slices.Contains(e.authors, p.ID) })
}

func (g *mentira) allVoted(r *Room) bool {
	for _, p := range g.online(r) {
		if _, ok := g.voted[p.ID]; !ok && g.canVote(p) {
			return false
		}
	}
	return true
}

func (g *mentira) writers(r *Room) int {
	if g.kind == "verdades" {
		return len(g.facts)
	}
	return len(g.written)
}

func (g *mentira) clearVotes() {
	g.voted = map[string]int{}
	for _, e := range g.order {
		e.votes = 0
	}
}

func (g *mentira) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "write":
		if g.phase != "write" || g.kind == "verdades" {
			return errors.New("a hora de escrever acabou")
		}
		var s string
		if json.Unmarshal(data, &s) != nil {
			return errors.New("texto inválido")
		}
		if s = tidy(s, mtMaxText); s == "" {
			delete(g.written, p.ID)
			return nil
		}
		g.written[p.ID] = s
	case "facts":
		if g.phase != "write" || g.kind != "verdades" {
			return errors.New("a hora de escrever acabou")
		}
		var f mtFacts
		if json.Unmarshal(data, &f) != nil || len(f.Facts) != 3 || f.Lie < 0 || f.Lie > 2 {
			return errors.New("escreva 3 frases e marque a mentira")
		}
		for i := range f.Facts {
			if f.Facts[i] = tidy(f.Facts[i], mtMaxText); f.Facts[i] == "" {
				return errors.New("escreva as 3 frases")
			}
		}
		g.facts[p.ID] = &f
	case "vote":
		if g.phase != "vote" {
			return errors.New("não é hora de votar")
		}
		var i int
		if json.Unmarshal(data, &i) != nil || i < 0 || i >= len(g.order) {
			return errors.New("voto inválido")
		}
		if !g.canVote(p) || g.kind != "verdades" && slices.Contains(g.order[i].authors, p.ID) {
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
		return nil
	case "merge", "reject":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "vote" || g.kind == "verdades" {
			return errors.New("só na votação")
		}
		var x []int
		if json.Unmarshal(data, &x) != nil || len(x) == 0 || slices.ContainsFunc(x, func(i int) bool { return i < 0 || i >= len(g.order) }) {
			return errors.New("escolha as respostas")
		}
		if kind == "reject" {
			if g.order[x[0]].real {
				return errors.New("essa é a verdadeira")
			}
			g.order = slices.Delete(g.order, x[0], x[0]+1)
			g.rejected++
		} else {
			if len(x) != 2 || x[0] == x[1] || g.order[x[0]].real || g.order[x[1]].real {
				return errors.New("escolha duas respostas inventadas")
			}
			a, b := g.order[x[0]], g.order[x[1]]
			a.authors = append(a.authors, b.authors...)
			g.order = slices.Delete(g.order, x[1], x[1]+1)
		}
		g.clearVotes()
		if fakes := slices.IndexFunc(g.order, func(e *mtEntry) bool { return !e.real }); fakes < 0 {
			g.reveal(r)
		}
		return nil
	case "skip":
		if !r.controls(p) {
			return errHostOnly
		}
		g.Timeout(r)
		return nil
	default:
		return errors.New("jogada inválida")
	}
	if n := len(g.online(r)); g.writers(r) >= n {
		g.toVote(r)
	}
	return nil
}

func (g *mentira) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	switch g.phase {
	case "write":
		delete(g.written, p.ID)
		delete(g.facts, p.ID)
		if w := g.writers(r); w > 0 && w >= len(g.online(r)) {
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

type mtCard struct {
	Text    string   `json:"text"`
	Mine    bool     `json:"mine,omitempty"`
	Real    bool     `json:"real,omitempty"`    // so no resultado
	Votes   int      `json:"votes,omitempty"`   // so no resultado
	Authors []string `json:"authors,omitempty"` // so no resultado
}

type mtView struct {
	Phase    string         `json:"phase"`
	Round    int            `json:"round"`
	Rounds   int            `json:"rounds"`
	Kind     string         `json:"kind"`
	Prompt   string         `json:"prompt"`
	Answer   string         `json:"answer,omitempty"` // a verdadeira, so no resultado
	Done     []string       `json:"done"`
	Mine     string         `json:"mine,omitempty"`
	MyFacts  *mtFacts       `json:"myFacts,omitempty"`
	Subject  string         `json:"subject,omitempty"` // verdades: de quem sao as frases
	Entries  []mtCard       `json:"entries,omitempty"`
	Vote     *int           `json:"vote,omitempty"`
	Gained   map[string]int `json:"gained,omitempty"`
	Rejected int            `json:"rejected,omitempty"`
}

func (g *mentira) View(_ *Room, p *Player) any {
	v := mtView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Kind: g.kind, Prompt: g.item.Q, Done: []string{}, Rejected: g.rejected}
	if g.phase == "write" {
		for id := range g.written {
			v.Done = append(v.Done, id)
		}
		for id := range g.facts {
			v.Done = append(v.Done, id)
		}
		if p != nil {
			v.Mine, v.MyFacts = g.written[p.ID], g.facts[p.ID]
		}
		slices.Sort(v.Done)
		return v
	}
	if g.kind == "verdades" && len(g.subjects) > 0 {
		v.Subject = g.subjects[g.subject]
	}
	for id := range g.voted {
		v.Done = append(v.Done, id)
	}
	slices.Sort(v.Done)
	for _, e := range g.order {
		c := mtCard{Text: e.text, Mine: p != nil && slices.Contains(e.authors, p.ID) && g.kind != "verdades"}
		if g.phase == "reveal" {
			c.Real, c.Votes, c.Authors = e.real, e.votes, e.authors
		}
		v.Entries = append(v.Entries, c)
	}
	if g.phase == "reveal" {
		v.Gained = g.gained
		if g.hasReal() {
			v.Answer = g.item.A
		}
	}
	if p != nil {
		if i, ok := g.voted[p.ID]; ok {
			v.Vote = &i
		}
	}
	return v
}
