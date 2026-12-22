package games

import (
	"encoding/json"
	"errors"
	"slices"
	"time"
)

// Sequencia Maluca (issue #108), inspirada no brinquedo classico de memoria: quatro
// botoes coloridos, cada um com seu som. O telao toca uma sequencia que cresce a cada
// rodada e fica mais rapida; cada um repete no celular.
//   - "all": todos ao mesmo tempo; errou ou estourou o tempo = fora. Ultimo de pe ganha.
//   - "turn": um de cada vez repete a mesma sequencia (bom com um celular revezando);
//     acertou, ela cresce para o proximo; errou, perde uma vida.

const (
	sqPads     = 4
	sqResult   = 3 * time.Second
	sqWinBonus = 3
)

type sqOptions struct {
	Mode  string `json:"mode"`  // all | turn
	Lives int    `json:"lives"` // vidas no modo vez
	Start int    `json:"start"` // tamanho inicial
}

type sequencia struct {
	opt      sqOptions
	seq      []int
	phase    string // show | input | result
	show     int    // conta as exibicoes (o celular reinicia a animacao)
	progress map[string]int
	status   map[string]string // play | done | out
	lives    map[string]int
	turn     string
	failed   string // quem errou por ultimo (modo vez)
}

func sequenciaDef() Def {
	return Def{ID: "sequencia", Name: "Sequência Maluca", Min: 1,
		About: "Quatro botões, quatro sons: decore a sequência do telão e repita no celular.",
		New: func(raw json.RawMessage) (Game, error) {
			o := sqOptions{Mode: "all", Lives: 2, Start: 3}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			if o.Mode != "turn" {
				o.Mode = "all"
			}
			o.Lives, o.Start = min(max(o.Lives, 1), 3), min(max(o.Start, 1), 6)
			return &sequencia{opt: o}, nil
		}}
}

// stepMs: tempo de cada botao aceso; acelera com o tamanho.
func (g *sequencia) stepMs() int { return max(260, 720-30*len(g.seq)) }

func (g *sequencia) Start(r *Room) {
	g.status, g.lives = map[string]string{}, map[string]int{}
	for _, p := range r.Players() {
		g.status[p.ID], g.lives[p.ID] = "play", g.opt.Lives
	}
	g.turn = r.Players()[0].ID
	for range g.opt.Start - 1 {
		g.seq = append(g.seq, pick(sqPads))
	}
	g.grow(r)
}

func (g *sequencia) grow(r *Room) {
	g.seq = append(g.seq, pick(sqPads))
	g.play(r)
}

// play mostra a sequencia no telao; depois vem a vez de repetir.
func (g *sequencia) play(r *Room) {
	g.phase, g.failed = "show", ""
	g.show++
	g.progress = map[string]int{}
	r.Timer(time.Duration(len(g.seq)*g.stepMs()+1200) * time.Millisecond)
}

func (g *sequencia) inputTime() time.Duration {
	return time.Duration(4000+len(g.seq)*1100) * time.Millisecond
}

func (g *sequencia) alive(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return g.status[p.ID] == "out" })
}

func (g *sequencia) Timeout(r *Room) {
	switch g.phase {
	case "show":
		g.phase = "input"
		if g.opt.Mode == "all" {
			for _, p := range g.alive(r) {
				g.status[p.ID] = "play"
			}
		}
		r.Timer(g.inputTime())
	case "input": // tempo esgotado
		if g.opt.Mode == "turn" {
			g.miss(r, g.turn)
			return
		}
		for _, p := range g.alive(r) {
			if g.status[p.ID] == "play" {
				g.status[p.ID] = "out"
			}
		}
		g.endRound(r)
	case "result":
		g.after(r)
	}
}

// endRound (modo todos): todos terminaram ou cairam.
func (g *sequencia) endRound(r *Room) {
	for _, p := range g.alive(r) {
		p.Score++
	}
	g.phase = "result"
	r.Timer(sqResult)
}

// miss (modo vez): quem errou perde uma vida.
func (g *sequencia) miss(r *Room, id string) {
	g.lives[id]--
	if g.lives[id] <= 0 {
		g.status[id] = "out"
	}
	g.failed, g.phase = id, "result"
	r.Timer(sqResult)
}

func (g *sequencia) passTurn(r *Room) {
	ps := r.Players()
	i := slices.IndexFunc(ps, func(p *Player) bool { return p.ID == g.turn })
	for k := 1; k <= len(ps); k++ {
		if p := ps[(i+k+len(ps))%len(ps)]; g.status[p.ID] != "out" {
			g.turn = p.ID
			return
		}
	}
}

func (g *sequencia) over(r *Room) bool {
	a := g.alive(r)
	solo := len(r.Players()) == 1
	if len(a) > 1 || solo && len(a) == 1 {
		return false
	}
	if len(a) == 1 && !solo {
		a[0].Score += sqWinBonus
	}
	r.Finish()
	return true
}

// after: depois do resultado, nova sequencia (ou fim).
func (g *sequencia) after(r *Room) {
	if g.over(r) {
		return
	}
	if g.opt.Mode == "turn" {
		failed := g.failed != ""
		g.passTurn(r)
		if failed {
			g.play(r) // a mesma sequencia para o proximo
			return
		}
	}
	g.grow(r)
}

func (g *sequencia) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if kind == "replay" && r.controls(p) && g.phase == "input" { // anfitriao repete a exibicao
		g.play(r)
		return nil
	}
	if kind != "tap" || g.phase != "input" || g.status[p.ID] != "play" {
		return nil
	}
	if g.opt.Mode == "turn" && p.ID != g.turn {
		return errors.New("espere a sua vez")
	}
	var n int
	if json.Unmarshal(data, &n) != nil || n < 0 || n >= sqPads {
		return errors.New("botão inválido")
	}
	i := g.progress[p.ID]
	if g.seq[i] != n {
		if g.opt.Mode == "turn" {
			g.miss(r, p.ID)
			return nil
		}
		g.status[p.ID] = "out"
	} else if i+1 == len(g.seq) {
		g.progress[p.ID] = i + 1
		if g.opt.Mode == "turn" {
			p.Score++
			g.phase = "result"
			r.Timer(sqResult)
			return nil
		}
		g.status[p.ID] = "done"
	} else {
		g.progress[p.ID] = i + 1
		return nil
	}
	for _, q := range g.alive(r) {
		if g.status[q.ID] == "play" {
			return nil
		}
	}
	g.endRound(r)
	return nil
}

func (g *sequencia) Left(r *Room, p *Player) {
	delete(g.status, p.ID)
	if len(r.Players()) == 0 || g.over(r) {
		return
	}
	if g.opt.Mode == "turn" && p.ID == g.turn {
		g.passTurn(r)
		g.play(r)
		return
	}
	if g.opt.Mode == "all" && g.phase == "input" {
		for _, q := range g.alive(r) {
			if g.status[q.ID] == "play" {
				return
			}
		}
		g.endRound(r)
	}
}

type sqView struct {
	Mode     string            `json:"mode"`
	Phase    string            `json:"phase"`
	Seq      []int             `json:"seq,omitempty"` // so na exibicao (no resto, so o tamanho)
	Len      int               `json:"len"`
	Step     int               `json:"step"`
	Show     int               `json:"show"`
	Progress map[string]int    `json:"progress"`
	Status   map[string]string `json:"status"`
	Lives    map[string]int    `json:"lives,omitempty"`
	Max      int               `json:"max,omitempty"`
	Turn     string            `json:"turn,omitempty"`
	Failed   string            `json:"failed,omitempty"`
}

func (g *sequencia) View(_ *Room, _ *Player) any {
	v := sqView{Mode: g.opt.Mode, Phase: g.phase, Len: len(g.seq), Step: g.stepMs(), Show: g.show, Progress: g.progress, Status: g.status}
	if g.phase != "input" {
		v.Seq = g.seq
	}
	if g.opt.Mode == "turn" {
		v.Lives, v.Max, v.Turn, v.Failed = g.lives, g.opt.Lives, g.turn, g.failed
	}
	return v
}
