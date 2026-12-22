package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Domino de Palavras (#108): cada palavra comeca com a ultima silaba da anterior
// ("casa" -> "sapato" -> "tomate"). Uma palavra por vez, com relogio; travou,
// repetiu ou o anfitriao anulou, sai. O ultimo que sobra ganha. O celular confere a
// palavra no repertorio (data/decks/bomba) e manda "known"; palavra desconhecida
// vale com "?" ate o anfitriao dizer que nao. Sem celular, o anfitriao digita ou
// marca por quem esta na vez.

const (
	dmOut      = 3 * time.Second // aviso de quem saiu
	dmWinBonus = 5
)

var dmStarts = strings.Split("casa,bola,pato,gato,sapato,janela,cavalo,banana,tomate,boneca,caneta,macaco,panela,cadeira,escola,chave,festa,piano,mesa,dado,lua,vaca,pipoca,camisa", ",")

type dmOptions struct {
	Seconds int    `json:"seconds"`
	Start   string `json:"start,omitempty"` // primeira palavra (vazio = sorteia)
}

type dmWord struct {
	Who   string `json:"who,omitempty"` // vazio = palavra inicial
	Word  string `json:"word"`
	Known bool   `json:"known"`
	No    bool   `json:"no,omitempty"`
}

type domino struct {
	opt   dmOptions
	phase string // turn | out
	turn  string
	alive map[string]bool
	chain []dmWord // so as que valem
	used  map[string]bool
	gone  string // quem acabou de sair
	why   string
}

func dominoDef() Def {
	return Def{ID: "domino", Name: "Dominó de Palavras", Min: 2,
		About: "Cada palavra começa com a última sílaba da anterior. Travou ou repetiu, sai!",
		New: func(raw json.RawMessage) (Game, error) {
			o := dmOptions{Seconds: 15}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds = min(max(o.Seconds, 6), 60)
			o.Start = tidy(o.Start, 24)
			return &domino{opt: o}, nil
		}}
}

func (g *domino) Start(r *Room) {
	g.alive, g.used = map[string]bool{}, map[string]bool{}
	for _, p := range r.Players() {
		g.alive[p.ID] = true
	}
	w := g.opt.Start
	if len(fold(w)) < 2 {
		w = dmStarts[pick(len(dmStarts))]
	}
	g.chain = []dmWord{{Word: w, Known: true}}
	g.used[fold(w)] = true
	g.turn = r.Players()[pick(len(r.Players()))].ID
	g.play(r)
}

func (g *domino) play(r *Room) {
	g.phase = "turn"
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *domino) last() string { return g.chain[len(g.chain)-1].Word }

func (g *domino) pass(r *Room) {
	ps := r.Players()
	i := slices.IndexFunc(ps, func(p *Player) bool { return p.ID == g.turn })
	for k := 1; k <= len(ps); k++ {
		if p := ps[(i+k+len(ps))%len(ps)]; g.alive[p.ID] {
			g.turn = p.ID
			return
		}
	}
}

func (g *domino) left(r *Room) []*Player {
	return slices.DeleteFunc(slices.Clone(r.Players()), func(p *Player) bool { return !g.alive[p.ID] })
}

func (g *domino) over(r *Room) bool {
	a := g.left(r)
	if len(a) > 1 {
		return false
	}
	if len(a) == 1 {
		a[0].Score += dmWinBonus
	}
	r.Finish()
	return true
}

// eliminate tira id do jogo e mostra o aviso.
func (g *domino) eliminate(r *Room, id, why string) {
	g.alive[id] = false
	g.gone, g.why, g.phase = id, why, "out"
	if g.turn == id {
		g.pass(r)
	}
	r.Timer(dmOut)
}

func (g *domino) Timeout(r *Room) {
	if g.phase == "turn" {
		g.eliminate(r, g.turn, "travou")
		return
	}
	if g.over(r) {
		return
	}
	g.gone, g.why = "", ""
	g.play(r)
}

func (g *domino) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	host := r.controls(p)
	switch kind {
	case "veto": // anfitriao: a ultima palavra nao vale; quem a disse sai
		if !host {
			return errHostOnly
		}
		w := g.chain[len(g.chain)-1]
		if w.Who == "" || g.phase != "turn" {
			return errors.New("não há palavra para anular")
		}
		g.chain = g.chain[:len(g.chain)-1]
		delete(g.used, fold(w.Word))
		if who := r.byID(w.Who); who != nil && who.Score > 0 {
			who.Score--
		}
		if g.alive[w.Who] {
			g.eliminate(r, w.Who, "não vale “"+w.Word+"”")
		}
		return nil
	case "stuck": // anfitriao: a pessoa da vez desistiu (sem celular)
		if !host {
			return errHostOnly
		}
		if g.phase == "turn" {
			g.eliminate(r, g.turn, "travou")
		}
		return nil
	case "word":
	default:
		return nil
	}
	if g.phase != "turn" {
		return nil
	}
	if p.ID != g.turn && !host {
		return errors.New("espere a sua vez")
	}
	var a struct {
		Word  string `json:"word"`
		Known bool   `json:"known"`
	}
	if json.Unmarshal(data, &a) != nil {
		return errors.New("palavra inválida")
	}
	w := fold(a.Word)
	if len([]rune(w)) < 3 || strings.Contains(w, " ") || strings.ContainsAny(w, "0123456789") {
		return errors.New("uma palavra só, com 3 letras ou mais")
	}
	if !dominoFits(g.last(), w) {
		full, _ := dominoNeed(g.last())
		return errors.New("tem que começar com " + strings.ToUpper(full))
	}
	if g.used[w] {
		return errors.New("essa já foi! tente outra")
	}
	g.used[w] = true
	if who := r.byID(g.turn); who != nil {
		who.Score++
	}
	g.chain = append(g.chain, dmWord{Who: g.turn, Word: tidy(a.Word, 24), Known: a.Known})
	g.pass(r)
	g.play(r)
	return nil
}

func (g *domino) Left(r *Room, p *Player) {
	delete(g.alive, p.ID)
	if g.over(r) {
		return
	}
	if p.ID == g.turn {
		g.turn = g.left(r)[0].ID
		if g.phase == "turn" {
			g.play(r)
		}
	}
}

type dmView struct {
	Phase string          `json:"phase"`
	Turn  string          `json:"turn"`
	Need  string          `json:"need"`            // silaba pedida
	Loose string          `json:"loose,omitempty"` // versao mais solta que tambem vale
	Alive map[string]bool `json:"alive"`
	Chain []dmWord        `json:"chain"` // ultimas palavras
	Total int             `json:"total"`
	Gone  string          `json:"gone,omitempty"`
	Why   string          `json:"why,omitempty"`
}

func (g *domino) View(_ *Room, _ *Player) any {
	full, loose := dominoNeed(g.last())
	c := g.chain[max(0, len(g.chain)-8):]
	return dmView{g.phase, g.turn, strings.ToUpper(full), strings.ToUpper(loose), g.alive, c, len(g.chain) - 1, g.gone, g.why}
}
