package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Quem da Familia?: uma pergunta bem-humorada por rodada ("Quem demora mais no
// banho?"); cada um vota em alguem da sala (inclusive quem esta sem celular, cadastrado
// pelo nome). O telao revela o mais votado com foto e carimbo. Quem votou igual a
// maioria ganha 1 ponto. O anfitriao pode votar por quem esta sem celular.

const (
	qfVoteFor   = 40 * time.Second
	qfRevealFor = 9 * time.Second
	qfMaxPrompt = 120
)

var qfReserve = []string{
	"Quem demora mais no banho?",
	"Quem mais provavelmente dormiria no meio do filme?",
	"Quem come o último pedaço sem perguntar?",
	"Quem se perderia usando o GPS?",
	"Quem ri da própria piada antes de terminar?",
	"Quem sobreviveria mais tempo numa ilha deserta?",
	"Quem esquece onde deixou o celular estando com ele na mão?",
	"Quem viraria famoso na internet sem querer?",
}

type qfOptions struct {
	Rounds  int      `json:"rounds"`
	Seconds int      `json:"seconds"`
	Prompts []string `json:"prompts,omitempty"`
	Extra   []string `json:"extra,omitempty"` // pessoas sem celular (so o nome)
	NoSelf  bool     `json:"noSelf,omitempty"`
}

type quemFamilia struct {
	opt     qfOptions
	prompts []string
	phase   string // vote | reveal
	round   int
	prompt  string
	votes   map[string]string // eleitor (id ou x:N) -> alvo (id ou x:N)
	top     []string
	gained  map[string]int
}

func quemFamiliaDef() Def {
	return Def{ID: "quemfamilia", Name: "Quem da Família?", Min: 2,
		About: "Perguntas bem-humoradas sobre a família: todo mundo vota em alguém da sala e o telão revela quem levou.",
		New: func(raw json.RawMessage) (Game, error) {
			o := qfOptions{Rounds: 8, Seconds: 30}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds, o.Seconds = min(max(o.Rounds, 1), 30), min(max(o.Seconds, 10), 120)
			g := &quemFamilia{opt: o}
			for i, q := range o.Prompts {
				if q = tidy(q, qfMaxPrompt); q != "" && i < 500 && !slices.Contains(g.prompts, q) {
					g.prompts = append(g.prompts, q)
				}
			}
			if len(g.prompts) == 0 {
				g.prompts = slices.Clone(qfReserve)
			}
			var extra []string
			for _, n := range o.Extra {
				if n = tidy(n, 24); n != "" && len(extra) < 12 {
					extra = append(extra, n)
				}
			}
			g.opt.Extra, g.opt.Prompts = extra, nil
			return g, nil
		}}
}

func (g *quemFamilia) Start(r *Room) { g.next(r) }

func (g *quemFamilia) next(r *Room) {
	if g.round >= g.opt.Rounds || len(g.prompts) == 0 {
		r.Finish()
		return
	}
	g.round++
	i := pick(len(g.prompts))
	g.prompt = g.prompts[i]
	g.prompts = slices.Delete(g.prompts, i, i+1)
	g.phase, g.votes, g.top, g.gained = "vote", map[string]string{}, nil, map[string]int{}
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *quemFamilia) valid(r *Room, id string) bool {
	if n, ok := strings.CutPrefix(id, "x:"); ok {
		i, err := strconv.Atoi(n)
		return err == nil && i >= 0 && i < len(g.opt.Extra)
	}
	return r.byID(id) != nil
}

func (g *quemFamilia) allVoted(r *Room) bool {
	for _, p := range r.Players() {
		if _, ok := g.votes[p.ID]; !ok && p.online() {
			return false
		}
	}
	return true
}

func (g *quemFamilia) reveal(r *Room) {
	g.phase = "reveal"
	count := map[string]int{}
	best := 0
	for _, t := range g.votes {
		count[t]++
		best = max(best, count[t])
	}
	for t, n := range count {
		if n == best {
			g.top = append(g.top, t)
		}
	}
	slices.Sort(g.top)
	if len(g.top) <= 2 { // empate de muitos nao premia ninguem
		for voter, t := range g.votes {
			if slices.Contains(g.top, t) {
				if p := r.byID(voter); p != nil {
					p.Score++
					g.gained[voter]++
				}
			}
		}
	}
	r.Timer(qfRevealFor)
}

func (g *quemFamilia) Timeout(r *Room) {
	if g.phase == "vote" {
		g.reveal(r)
		return
	}
	g.next(r)
}

func (g *quemFamilia) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	switch kind {
	case "vote", "voteFor":
		if g.phase != "vote" {
			return errors.New("não é hora de votar")
		}
		var v struct{ As, T string }
		if kind == "vote" {
			if json.Unmarshal(data, &v.T) != nil {
				return errors.New("voto inválido")
			}
			v.As = p.ID
		} else {
			if !r.controls(p) {
				return errHostOnly
			}
			if json.Unmarshal(data, &v) != nil || !strings.HasPrefix(v.As, "x:") || !g.valid(r, v.As) {
				return errors.New("voto inválido")
			}
		}
		if !g.valid(r, v.T) {
			return errors.New("voto inválido")
		}
		if g.opt.NoSelf && v.T == v.As {
			return errors.New("não vale votar em você")
		}
		g.votes[v.As] = v.T
		if g.allVoted(r) && len(g.votes) >= len(r.Players())+len(g.opt.Extra) {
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

func (g *quemFamilia) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
	}
}

type qfTally struct {
	ID     string   `json:"id"`
	Votes  int      `json:"votes"`
	Voters []string `json:"voters"`
}

type qfView struct {
	Phase  string         `json:"phase"`
	Round  int            `json:"round"`
	Rounds int            `json:"rounds"`
	Prompt string         `json:"prompt"`
	Extra  []string       `json:"extra"` // nomes de quem esta sem celular; alvo = "x:indice"
	NoSelf bool           `json:"noSelf,omitempty"`
	Done   []string       `json:"done"`
	Vote   string         `json:"vote,omitempty"`
	Tally  []qfTally      `json:"tally,omitempty"` // so no resultado, do mais votado ao menos
	Top    []string       `json:"top,omitempty"`
	Gained map[string]int `json:"gained,omitempty"`
}

func (g *quemFamilia) View(_ *Room, p *Player) any {
	v := qfView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Prompt: g.prompt, Extra: g.opt.Extra, NoSelf: g.opt.NoSelf, Done: []string{}}
	for id := range g.votes {
		v.Done = append(v.Done, id)
	}
	slices.Sort(v.Done)
	if p != nil {
		v.Vote = g.votes[p.ID]
	}
	if g.phase == "reveal" {
		by := map[string]*qfTally{}
		for voter, t := range g.votes {
			if by[t] == nil {
				by[t] = &qfTally{ID: t}
			}
			by[t].Votes++
			by[t].Voters = append(by[t].Voters, voter)
		}
		for _, t := range by {
			slices.Sort(t.Voters)
			v.Tally = append(v.Tally, *t)
		}
		slices.SortFunc(v.Tally, func(a, b qfTally) int {
			if a.Votes != b.Votes {
				return b.Votes - a.Votes
			}
			return strings.Compare(a.ID, b.ID)
		})
		v.Top, v.Gained = g.top, g.gained
	}
	return v
}
