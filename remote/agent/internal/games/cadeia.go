package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Telefone Rabiscado: cada um escreve uma frase; ela passa para o vizinho, que a
// desenha; o proximo descreve o desenho; o seguinte desenha a descricao, e assim
// por diante. No fim, o telao mostra cada corrente passo a passo e todos dao uma
// estrela no melhor momento de cada uma (vale 1 ponto para o autor).
// A IA escreve e descreve, mas nao desenha (o desenho dela fica em branco).

const (
	cdMaxText  = 80
	cdStepShow = 6 * time.Second  // cada passo da corrente no telao
	cdChainEnd = 12 * time.Second // corrente inteira, para dar as estrelas
)

type cdOptions struct {
	Write int `json:"write"` // segundos para escrever/descrever
	Draw  int `json:"draw"`  // segundos para desenhar
}

type cdEntry struct {
	author  string
	text    string
	strokes []Stroke
	stars   map[string]bool
}

type cadeia struct {
	opt    cdOptions
	ids    []string // ordem fixa da partida
	steps  int
	step   int
	phase  string       // play | show
	chains [][]*cdEntry // chains[c][k]
	sent   map[string]bool
	chain  int            // corrente sendo mostrada
	shown  int            // passos ja mostrados
	starOf map[string]int // estrela de cada um na corrente mostrada (indice do passo)
}

func cadeiaDef() Def {
	return Def{ID: "cadeia", Name: "Telefone Rabiscado", Min: 3,
		About: "Frase vira desenho, desenho vira frase... No fim, o telão revela cada corrente e a sala ri do caminho.",
		New: func(raw json.RawMessage) (Game, error) {
			o := cdOptions{Write: 45, Draw: 90}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Write, o.Draw = min(max(o.Write, 20), 120), min(max(o.Draw, 40), 180)
			return &cadeia{opt: o}, nil
		}}
}

func (g *cadeia) Start(r *Room) {
	for _, p := range r.Players() {
		g.ids = append(g.ids, p.ID)
	}
	g.steps = len(g.ids)
	g.chains = make([][]*cdEntry, len(g.ids))
	for c := range g.chains {
		g.chains[c] = make([]*cdEntry, g.steps)
	}
	g.phase, g.step = "play", -1
	g.nextStep(r)
}

func drawStep(k int) bool { return k%2 == 1 }

// chainOf: a corrente em que o jogador i trabalha no passo k.
func (g *cadeia) chainOf(i, k int) int { return (i + k) % len(g.ids) }

func (g *cadeia) nextStep(r *Room) {
	g.step++
	if g.step >= g.steps {
		g.phase, g.chain, g.shown, g.starOf = "show", 0, 1, map[string]int{}
		r.Timer(cdStepShow)
		return
	}
	g.sent = map[string]bool{}
	d := g.opt.Write
	if drawStep(g.step) {
		d = g.opt.Draw
	}
	r.Timer(time.Duration(d) * time.Second)
}

// entry devolve (criando) o que o jogador i faz no passo atual.
func (g *cadeia) entry(i int) *cdEntry {
	c := g.chainOf(i, g.step)
	if g.chains[c][g.step] == nil {
		g.chains[c][g.step] = &cdEntry{author: g.ids[i]}
	}
	return g.chains[c][g.step]
}

// waiting: quem ainda falta mandar neste passo.
func (g *cadeia) waiting(r *Room) int {
	n := 0
	for _, id := range g.ids {
		p := r.byID(id)
		if p == nil || !p.online() || g.sent[id] || p.AI && drawStep(g.step) {
			continue
		}
		n++
	}
	return n
}

func (g *cadeia) closeStep(r *Room) {
	for i := range g.ids {
		g.entry(i) // quem nao mandou fica em branco
	}
	g.nextStep(r)
}

func (g *cadeia) Timeout(r *Room) {
	if g.phase == "play" {
		g.closeStep(r)
		return
	}
	g.advanceShow(r)
}

func (g *cadeia) advanceShow(r *Room) {
	if g.shown < g.steps {
		g.shown++
		if g.shown == g.steps {
			r.Timer(cdChainEnd)
		} else {
			r.Timer(cdStepShow)
		}
		return
	}
	for id, k := range g.starOf {
		if e := g.chains[g.chain][k]; e != nil {
			if p := r.byID(e.author); p != nil && e.author != id {
				p.Score++
			}
		}
	}
	if g.chain+1 >= len(g.chains) {
		r.Finish()
		return
	}
	g.chain, g.shown, g.starOf = g.chain+1, 1, map[string]int{}
	r.Timer(cdStepShow)
}

func (g *cadeia) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	i := slices.Index(g.ids, p.ID)
	switch kind {
	case "text", "drawing":
		if g.phase != "play" {
			return errors.New("a hora de jogar acabou")
		}
		if i < 0 {
			return errors.New("você entrou depois; espere a próxima partida")
		}
		e := g.entry(i)
		if drawStep(g.step) != (kind == "drawing") {
			return errors.New("não é essa a vez")
		}
		if kind == "text" {
			var t string
			_ = json.Unmarshal(data, &t)
			if t = tidy(t, cdMaxText); t == "" {
				return errors.New("escreva alguma coisa")
			}
			e.text = t
		} else {
			list, err := parseSketch(data)
			if err != nil {
				return err
			}
			if len(list) == 0 {
				return errors.New("desenhe alguma coisa")
			}
			e.strokes = list
		}
		g.sent[p.ID] = true
		if g.waiting(r) == 0 {
			g.closeStep(r)
		}
	case "star":
		if g.phase != "show" {
			return errors.New("as estrelas são no fim")
		}
		var k int
		if json.Unmarshal(data, &k) != nil || k < 0 || k >= g.shown {
			return errors.New("estrela inválida")
		}
		if e := g.chains[g.chain][k]; e == nil || e.author == p.ID {
			return errors.New("não vale estrela no seu")
		}
		g.starOf[p.ID] = k
	case "next":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase == "play" {
			g.closeStep(r)
		} else {
			g.advanceShow(r)
		}
	default:
		return errors.New("jogada inválida")
	}
	return nil
}

func (g *cadeia) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	delete(g.starOf, p.ID)
	if g.phase == "play" && g.waiting(r) == 0 {
		g.closeStep(r)
	}
}

type cdItem struct {
	Author  string   `json:"author"`
	Text    string   `json:"text,omitempty"`
	Strokes []Stroke `json:"strokes,omitempty"`
	Draw    bool     `json:"draw,omitempty"`
	Stars   int      `json:"stars,omitempty"`
}

type cdView struct {
	Phase string   `json:"phase"`
	Step  int      `json:"step"`
	Steps int      `json:"steps"`
	Draw  bool     `json:"draw"` // este passo e de desenhar
	Done  []string `json:"done"`
	// Prompt: o que este celular recebe para trabalhar (frase ou desenho do vizinho).
	Prompt *cdItem `json:"prompt,omitempty"`
	Sent   bool    `json:"sent,omitempty"`
	Mine   *cdItem `json:"mine,omitempty"`
	Out    bool    `json:"out,omitempty"` // entrou depois do comeco
	// Na revelacao:
	Chain  int      `json:"chain"`
	Chains int      `json:"chains"`
	Owner  string   `json:"owner,omitempty"` // quem comecou a corrente
	Items  []cdItem `json:"items,omitempty"`
	Star   *int     `json:"star,omitempty"`
}

func (e *cdEntry) item(k int) cdItem {
	return cdItem{Author: e.author, Text: e.text, Strokes: e.strokes, Draw: drawStep(k)}
}

func (g *cadeia) View(_ *Room, p *Player) any {
	v := cdView{Phase: g.phase, Step: g.step, Steps: g.steps, Draw: drawStep(g.step), Done: []string{}, Chains: len(g.chains), Chain: g.chain}
	if g.phase == "play" {
		for _, id := range g.ids {
			if g.sent[id] {
				v.Done = append(v.Done, id)
			}
		}
		if p == nil {
			return v
		}
		i := slices.Index(g.ids, p.ID)
		if i < 0 {
			v.Out = true
			return v
		}
		c := g.chainOf(i, g.step)
		if g.step > 0 {
			if e := g.chains[c][g.step-1]; e != nil {
				it := e.item(g.step - 1)
				v.Prompt = &it
			} else {
				v.Prompt = &cdItem{Draw: drawStep(g.step - 1)}
			}
		}
		v.Sent = g.sent[p.ID]
		if e := g.chains[c][g.step]; e != nil && v.Sent {
			it := e.item(g.step)
			v.Mine = &it
		}
		return v
	}
	v.Owner = g.ids[g.chain]
	stars := map[int]int{}
	for _, k := range g.starOf {
		stars[k]++
	}
	for k := range g.shown {
		e := g.chains[g.chain][k]
		if e == nil {
			v.Items = append(v.Items, cdItem{Draw: drawStep(k)})
			continue
		}
		it := e.item(k)
		it.Stars = stars[k]
		v.Items = append(v.Items, it)
	}
	if p != nil {
		if k, ok := g.starOf[p.ID]; ok {
			v.Star = &k
		}
	}
	return v
}
