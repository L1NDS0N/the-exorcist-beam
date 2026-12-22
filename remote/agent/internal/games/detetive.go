package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
)

// Noite na Vila (issue #17): papeis secretos. De noite o Assassino escolhe em
// segredo, pelo celular, quem vai "receber a piscadela" (sai do jogo) e o Detetive
// investiga uma pessoa (descobre se e assassino). De dia, o telao narra quem caiu,
// todos discutem e votam no celular quem expulsar da vila. Os cidadaos vencem
// expulsando todos os assassinos; os assassinos vencem quando forem tantos quanto
// os outros vivos.

const (
	dtNight   = 40 * time.Second
	dtDawn    = 7 * time.Second
	dtVerdict = 7 * time.Second
	dtWinPts  = 3
	dtMaxLog  = 6
)

type dtOptions struct {
	Seconds int `json:"seconds"` // discussao + voto de dia
}

type detetive struct {
	opt       dtOptions
	order     []string
	killers   []string
	detective string
	dead      map[string]bool
	phase     string // night | dawn | day | verdict | end
	round     int
	target    string            // escolha dos assassinos nesta noite
	inspect   string            // escolha do detetive nesta noite
	inspected bool              // o detetive ja investigou nesta noite
	seen      map[string]bool   // detetive: id -> e assassino
	votes     map[string]string // dia: eleitor -> alvo ("" = ninguem)
	victim    string            // quem caiu na ultima noite
	out       string            // expulso no ultimo voto
	tally     map[string]int
	log       []string // narracao do telao
	winner    string   // vila | assassinos
}

func detetiveDef() Def {
	return Def{ID: "detetive", Name: "Noite na Vila", Min: 4,
		About: "Papéis secretos: o assassino age de noite, o detetive investiga e a vila vota de dia.",
		New: func(raw json.RawMessage) (Game, error) {
			o := dtOptions{Seconds: 120}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Seconds = min(max(o.Seconds, 45), 300)
			return &detetive{opt: o}, nil
		}}
}

func (g *detetive) Check(n int) error {
	if n < 4 {
		return errors.New("Noite na Vila é de 4 a 12 jogadores")
	}
	return nil
}

func (g *detetive) Start(r *Room) {
	for _, p := range r.Players() {
		g.order = append(g.order, p.ID)
	}
	ids := slices.Clone(g.order)
	for i := len(ids) - 1; i > 0; i-- {
		j := pick(i + 1)
		ids[i], ids[j] = ids[j], ids[i]
	}
	k := 1
	if len(ids) >= 8 {
		k = 2
	}
	g.killers, g.detective = slices.Clone(ids[:k]), ids[k]
	g.dead, g.seen = map[string]bool{}, map[string]bool{}
	g.night(r)
}

func (g *detetive) alive(id string) bool  { return slices.Contains(g.order, id) && !g.dead[id] }
func (g *detetive) killer(id string) bool { return slices.Contains(g.killers, id) }

func (g *detetive) living() []string {
	return slices.DeleteFunc(slices.Clone(g.order), func(id string) bool { return g.dead[id] })
}

func (g *detetive) say(r *Room, s string) {
	g.log = append(g.log, s)
	if len(g.log) > dtMaxLog {
		g.log = g.log[len(g.log)-dtMaxLog:]
	}
}

func (g *detetive) name(r *Room, id string) string {
	if p := r.byID(id); p != nil {
		return p.Name
	}
	return "alguém"
}

func (g *detetive) night(r *Room) {
	g.round++
	g.phase, g.target, g.inspect, g.inspected = "night", "", "", false
	g.say(r, "🌙 Noite "+strconv.Itoa(g.round)+": a vila dorme…")
	r.Timer(dtNight)
}

// nightDone: assassinos escolheram e o detetive (se vivo) ja investigou.
func (g *detetive) nightDone() bool {
	return g.target != "" && (g.inspected || !g.alive(g.detective))
}

func (g *detetive) dawn(r *Room) {
	g.victim = ""
	if g.target != "" && g.alive(g.target) {
		g.victim = g.target
		g.dead[g.target] = true
		g.say(r, "☀️ Amanheceu e "+g.name(r, g.target)+" levou a piscadela fatal.")
	} else {
		g.say(r, "☀️ Amanheceu e ninguém caiu esta noite.")
	}
	if g.check(r) {
		return
	}
	g.phase = "dawn"
	r.Timer(dtDawn)
}

func (g *detetive) day(r *Room) {
	g.phase, g.votes, g.tally, g.out = "day", map[string]string{}, nil, ""
	r.Timer(time.Duration(g.opt.Seconds) * time.Second)
}

func (g *detetive) verdict(r *Room) {
	g.tally = map[string]int{}
	for _, t := range g.votes {
		if t != "" {
			g.tally[t]++
		}
	}
	best, tie := "", false
	for _, id := range g.order {
		switch n := g.tally[id]; {
		case n == 0:
		case best == "" || n > g.tally[best]:
			best, tie = id, false
		case n == g.tally[best]:
			tie = true
		}
	}
	g.out = ""
	if best != "" && !tie {
		g.out = best
		g.dead[best] = true
		who := "um cidadão"
		if g.killer(best) {
			who = "um ASSASSINO"
		} else if best == g.detective {
			who = "o detetive"
		}
		g.say(r, "⚖️ A vila expulsou "+g.name(r, best)+", que era "+who+".")
	} else {
		g.say(r, "⚖️ Empate ou ninguém votado: ninguém saiu.")
	}
	if g.check(r) {
		return
	}
	g.phase = "verdict"
	r.Timer(dtVerdict)
}

// check encerra se um lado venceu.
func (g *detetive) check(r *Room) bool {
	k, others := 0, 0
	for _, id := range g.living() {
		if g.killer(id) {
			k++
		} else {
			others++
		}
	}
	switch {
	case k == 0:
		g.finish(r, "vila")
	case k >= others:
		g.finish(r, "assassinos")
	default:
		return false
	}
	return true
}

func (g *detetive) finish(r *Room, w string) {
	g.winner, g.phase = w, "end"
	if w == "vila" {
		g.say(r, "🎉 A vila venceu: não sobrou assassino!")
	} else {
		g.say(r, "🔪 Os assassinos tomaram a vila!")
	}
	for _, p := range r.Players() {
		if (w == "assassinos") == g.killer(p.ID) {
			p.Score += dtWinPts
			if !g.dead[p.ID] {
				p.Score++ // sobreviveu ate o fim
			}
		}
	}
	r.Finish()
}

func (g *detetive) Timeout(r *Room) {
	switch g.phase {
	case "night":
		g.dawn(r)
	case "dawn":
		g.day(r)
	case "day":
		g.verdict(r)
	case "verdict":
		g.night(r)
	}
}

func (g *detetive) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	if !slices.Contains(g.order, p.ID) {
		return errors.New("você está só assistindo")
	}
	if g.dead[p.ID] {
		return errors.New("você saiu do jogo: agora só assiste (sem dicas!)")
	}
	var id string
	_ = json.Unmarshal(data, &id)
	switch kind {
	case "kill":
		if g.phase != "night" || !g.killer(p.ID) {
			return errors.New("só o assassino age de noite")
		}
		if !g.alive(id) || g.killer(id) {
			return errors.New("escolha alguém vivo que não seja assassino")
		}
		g.target = id
	case "inspect":
		if g.phase != "night" || p.ID != g.detective {
			return errors.New("só o detetive investiga de noite")
		}
		if g.inspected {
			return errors.New("você já investigou esta noite")
		}
		if !g.alive(id) || id == p.ID {
			return errors.New("investigue outra pessoa viva")
		}
		g.inspect, g.inspected = id, true
		g.seen[id] = g.killer(id)
	case "vote":
		if g.phase != "day" {
			return errors.New("só dá para votar de dia")
		}
		if id != "" && (!g.alive(id) || id == p.ID) {
			return errors.New("vote em outra pessoa viva (ou em ninguém)")
		}
		g.votes[p.ID] = id
		if len(g.votes) == len(g.living()) {
			g.verdict(r)
		}
		return nil
	case "skip": // anfitriao encerra a discussao
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase == "day" {
			g.verdict(r)
		}
		return nil
	default:
		return errors.New("jogada inválida")
	}
	if g.nightDone() {
		g.dawn(r)
	}
	return nil
}

func (g *detetive) Left(r *Room, p *Player) {
	if !slices.Contains(g.order, p.ID) {
		return
	}
	g.order = slices.DeleteFunc(g.order, func(id string) bool { return id == p.ID })
	g.killers = slices.DeleteFunc(g.killers, func(id string) bool { return id == p.ID })
	delete(g.votes, p.ID)
	if g.phase == "end" {
		return
	}
	if len(g.order) < 3 {
		r.Finish()
		return
	}
	if g.check(r) {
		return
	}
	switch {
	case g.phase == "night" && g.nightDone():
		g.dawn(r)
	case g.phase == "day" && len(g.votes) >= len(g.living()):
		g.verdict(r)
	}
}

type dtView struct {
	Phase   string            `json:"phase"`
	Round   int               `json:"round"`
	Alive   []string          `json:"alive"`
	Dead    []string          `json:"dead,omitempty"`
	Killers int               `json:"killers"`
	Victim  string            `json:"victim,omitempty"`
	Out     string            `json:"out,omitempty"`
	Voted   []string          `json:"voted,omitempty"` // quem ja votou (sem o voto)
	Tally   map[string]int    `json:"tally,omitempty"`
	Log     []string          `json:"log"`
	Winner  string            `json:"winner,omitempty"`
	Roles   map[string]string `json:"roles,omitempty"` // so no fim
	// so no celular de cada um
	Role   string          `json:"role,omitempty"` // assassino | detetive | cidadao
	Mates  []string        `json:"mates,omitempty"`
	Seen   map[string]bool `json:"seen,omitempty"`
	Mine   string          `json:"mine,omitempty"` // alvo/investigado/voto atual
	Acted  bool            `json:"acted,omitempty"`
	IsDead bool            `json:"isDead,omitempty"`
}

func (g *detetive) role(id string) string {
	switch {
	case g.killer(id):
		return "assassino"
	case id == g.detective:
		return "detetive"
	}
	return "cidadao"
}

func (g *detetive) View(_ *Room, p *Player) any {
	v := dtView{Phase: g.phase, Round: g.round, Alive: g.living(), Killers: len(g.killers), Victim: g.victim,
		Out: g.out, Log: g.log, Winner: g.winner}
	for _, id := range g.order {
		if g.dead[id] {
			v.Dead = append(v.Dead, id)
		}
		if _, ok := g.votes[id]; ok && g.phase == "day" {
			v.Voted = append(v.Voted, id)
		}
	}
	if g.phase == "verdict" || g.phase == "end" {
		v.Tally = g.tally
	}
	if g.phase == "end" {
		v.Roles = map[string]string{}
		for _, id := range g.order {
			v.Roles[id] = g.role(id)
		}
	}
	if p == nil || !slices.Contains(g.order, p.ID) {
		return v
	}
	v.Role, v.IsDead = g.role(p.ID), g.dead[p.ID]
	switch v.Role {
	case "assassino":
		v.Mates = slices.DeleteFunc(slices.Clone(g.killers), func(id string) bool { return id == p.ID })
		if g.phase == "night" {
			v.Mine, v.Acted = g.target, g.target != ""
		}
	case "detetive":
		v.Seen = g.seen
		if g.phase == "night" {
			v.Mine, v.Acted = g.inspect, g.inspected
		}
	}
	if t, ok := g.votes[p.ID]; ok && g.phase == "day" {
		v.Mine, v.Acted = t, true
	}
	return v
}
