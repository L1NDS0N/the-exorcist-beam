package games

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Tres Pistas: times. A cada rodada um representante de cada time joga (em rodizio).
// Uma palavra secreta e tres pistas em frase, da mais enganosa a mais clara, valendo
// 10, 6 e 3. O time da vez chuta; errou, a mesma pista passa para o proximo time;
// todos erraram, abre a proxima pista. Ninguem acertou na 3a: rodada final da sala,
// todo mundo chuta e o palpite mais perto leva um bonus individual.

const (
	psReveal   = 8 * time.Second
	psBonus    = 5  // bonus da rodada final (dividido no empate)
	psMinClose = 40 // proximidade minima (0-100) para levar o bonus
	psMaxTrios = 600
)

var psValues = [3]int{10, 6, 3}

// psTrio e uma palavra com as tres pistas; vem do navegador do anfitriao (banco ou IA)
// e fica so no agente.
type psTrio struct {
	W      string   `json:"w"`
	Alt    []string `json:"alt,omitempty"`
	D      int      `json:"d,omitempty"`
	Cat    string   `json:"cat,omitempty"`
	Pistas []string `json:"pistas"`
}

type psOptions struct {
	Rounds  int      `json:"rounds"`
	Teams   int      `json:"teams"`
	Seconds int      `json:"seconds"` // por chute
	Final   string   `json:"final"`   // "digitar" (padrao) | "voz"
	Powers  bool     `json:"powers"`  // power-ups (padrao desligado)
	Level   string   `json:"level"`   // facil | medio | dificil | "" (misto)
	Trios   []psTrio `json:"trios"`
}

type psGuess struct {
	Team   int    `json:"team"`
	Player string `json:"player"`
	Text   string `json:"text"` // "" = tempo esgotado
	Clue   int    `json:"clue"`
	Steal  bool   `json:"steal,omitempty"`
}

type psClose struct {
	Player string `json:"player"`
	Text   string `json:"text"`
	Score  int    `json:"score"`
}

type pistas struct {
	opt      psOptions
	pool     []card
	trios    map[string]psTrio // pela palavra
	teams    [][]string
	next     []int // proximo representante de cada time
	reps     []string
	score    []int
	phase    string // teams | guess | final | voice | reveal
	round    int
	starter  int
	turn     int
	tried    int
	clue     int
	trio     psTrio
	guesses  []psGuess
	used     []map[string]bool // power-ups gastos por time
	double   []bool
	peek     []int // pista extra que o time ve (-1 = nenhuma)
	answers  map[string]string
	ranking  []psClose
	winTeam  int
	winner   string
	gained   map[string]int
	timeouts int
}

func pistasDef() Def {
	return Def{ID: "pistas", Name: "Três Pistas", Min: 2,
		About: "Times contra times: três pistas em frase, da mais enganosa à mais clara. Quem acerta cedo leva mais.",
		New: func(raw json.RawMessage) (Game, error) {
			o := psOptions{Rounds: 8, Teams: 2, Seconds: 30}
			if len(raw) > 0 && json.Unmarshal(raw, &o) != nil {
				return nil, errors.New("opções inválidas")
			}
			o.Rounds, o.Teams = min(max(o.Rounds, 1), 30), min(max(o.Teams, 2), 4)
			if o.Seconds != 0 {
				o.Seconds = min(max(o.Seconds, 10), 120)
			}
			if o.Final != "voz" {
				o.Final = "digitar"
			}
			g := &pistas{opt: o, trios: map[string]psTrio{}}
			lv := map[string]int{"facil": 1, "medio": 2, "dificil": 3}[o.Level]
			var all []card
			for _, t := range o.Trios[:min(len(o.Trios), psMaxTrios)] {
				t, ok := cleanTrio(t)
				if !ok || g.trios[fold(t.W)].W != "" {
					continue
				}
				g.trios[fold(t.W)] = t
				all = append(all, card{Word: t.W, Theme: t.Cat})
				if lv == 0 || t.D == lv || t.D == 0 {
					g.pool = append(g.pool, card{Word: t.W, Theme: t.Cat})
				}
			}
			if len(g.pool) < 3 {
				g.pool = all
			}
			if len(g.pool) < 3 {
				return nil, errors.New("faltam palavras com pistas; tente de novo")
			}
			g.opt.Trios = nil
			return g, nil
		}}
}

func cleanTrio(t psTrio) (psTrio, bool) {
	t.W, t.Cat = tidy(t.W, 30), tidy(t.Cat, 30)
	if len(fold(t.W)) < 2 || len(t.Pistas) != 3 {
		return t, false
	}
	ps := make([]string, 3)
	for i, p := range t.Pistas {
		if ps[i] = tidy(p, 140); len(fold(ps[i])) < 3 || sameWord(ps[i], t.W) {
			return t, false
		}
	}
	t.Pistas = ps
	var alt []string
	for _, a := range t.Alt[:min(len(t.Alt), 6)] {
		if a = tidy(a, 30); fold(a) != "" {
			alt = append(alt, a)
		}
	}
	t.Alt, t.D = alt, min(max(t.D, 0), 3)
	return t, true
}

// Start sorteia os times; o anfitriao pode embaralhar antes de comecar.
func (g *pistas) Start(r *Room) {
	g.phase = "teams"
	g.shuffle(r)
}

func (g *pistas) shuffle(r *Room) {
	var ids []string
	for _, p := range r.Players() {
		ids = append(ids, p.ID)
	}
	shuffle(ids)
	n := min(g.opt.Teams, len(ids))
	g.teams = make([][]string, n)
	for i, id := range ids {
		g.teams[i%n] = append(g.teams[i%n], id)
	}
	g.next, g.score, g.reps = make([]int, n), make([]int, n), make([]string, n)
	g.used, g.double, g.peek = make([]map[string]bool, n), make([]bool, n), make([]int, n)
	for i := range g.used {
		g.used[i] = map[string]bool{}
	}
}

func (g *pistas) online(r *Room, id string) bool {
	return slices.ContainsFunc(r.Players(), func(p *Player) bool { return p.ID == id && p.online() })
}

func (g *pistas) teamOf(id string) int {
	return slices.IndexFunc(g.teams, func(t []string) bool { return slices.Contains(t, id) })
}

func (g *pistas) nextRound(r *Room) {
	if g.round >= g.opt.Rounds {
		r.Finish()
		return
	}
	g.round++
	n := len(g.teams)
	for i, t := range g.teams { // rodizio: o proximo do time que esta no ar
		g.reps[i] = ""
		for k := range len(t) {
			id := t[(g.next[i]+k)%len(t)]
			if g.online(r, id) {
				g.reps[i], g.next[i] = id, (g.next[i]+k+1)%len(t)
				break
			}
		}
	}
	g.starter = (g.round - 1) % n
	g.turn, g.tried, g.clue = g.starter, 0, 0
	g.trio = g.trios[fold(r.Draw(g.pool).Word)]
	g.guesses, g.answers, g.ranking, g.winTeam, g.winner, g.gained, g.timeouts = nil, nil, nil, -1, "", nil, 0
	for i := range g.peek {
		g.peek[i] = -1
	}
	g.phase = "guess"
	if g.reps[g.turn] == "" {
		g.pass(r)
		return
	}
	g.clock(r)
}

func (g *pistas) clock(r *Room) {
	if g.opt.Seconds > 0 {
		r.Timer(time.Duration(g.opt.Seconds) * time.Second)
	} else {
		r.StopTimer()
	}
}

// pass: a vez vai ao proximo time; quando todos tentaram esta pista, abre a proxima.
func (g *pistas) pass(r *Room) {
	n := len(g.teams)
	for range 3 * n {
		g.tried++
		if g.tried >= n {
			g.tried = 0
			if g.clue++; g.clue > 2 {
				g.startFinal(r)
				return
			}
		}
		g.turn = (g.turn + 1) % n
		if g.reps[g.turn] != "" && g.online(r, g.reps[g.turn]) {
			g.clock(r)
			return
		}
	}
	g.startFinal(r)
}

func (g *pistas) worth(team int) int {
	v := psValues[min(g.clue, 2)]
	if team >= 0 && g.double[team] {
		v *= 2
	}
	return v
}

func (g *pistas) right(text string) bool {
	return sameWord(text, g.trio.W) || slices.ContainsFunc(g.trio.Alt, func(a string) bool { return sameWord(text, a) })
}

func (g *pistas) win(r *Room, team int, p *Player) {
	pts := g.worth(team)
	g.double[team] = false
	g.score[team] += pts
	g.winTeam, g.winner, g.gained = team, p.ID, map[string]int{}
	for _, id := range g.teams[team] {
		g.gained[id] = pts
	}
	g.reveal(r)
}

func (g *pistas) reveal(r *Room) {
	g.phase = "reveal"
	for _, p := range r.Players() {
		p.Score += g.gained[p.ID]
	}
	r.Timer(psReveal)
}

func (g *pistas) startFinal(r *Room) {
	g.answers = map[string]string{}
	if g.opt.Final == "voz" {
		g.phase = "voice"
		r.StopTimer()
		return
	}
	g.phase = "final"
	r.Timer(time.Duration(max(g.opt.Seconds, 20)+10) * time.Second)
}

// closeness: 0 a 100. Igual (ou resposta aceita) = 100; senao, o melhor entre
// edicao (Levenshtein), trigramas e prefixo comum.
func closeness(guess, word string, alt []string) int {
	best := 0
	for _, w := range append([]string{word}, alt...) {
		if sameWord(guess, w) {
			return 100
		}
		a, b := strings.ReplaceAll(fold(guess), " ", ""), strings.ReplaceAll(fold(w), " ", "")
		if a == "" || b == "" {
			continue
		}
		ra, rb := []rune(a), []rune(b)
		long := max(len(ra), len(rb))
		s := 90 * (long - levenshtein(ra, rb)) / long
		s = max(s, int(90*trigrams(a, b)))
		pre := 0
		for pre < min(len(ra), len(rb)) && ra[pre] == rb[pre] {
			pre++
		}
		s = max(s, 60*pre/len(rb))
		best = max(best, s)
	}
	return min(best, 99)
}

func levenshtein(a, b []rune) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := 1
			if a[i-1] == b[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev = cur
	}
	return prev[len(b)]
}

// trigrams: semelhanca de Dice entre os trigramas (com bordas).
func trigrams(a, b string) float64 {
	set := func(s string) map[string]int {
		r := []rune("  " + s + " ")
		m := map[string]int{}
		for i := 0; i+3 <= len(r); i++ {
			m[string(r[i:i+3])]++
		}
		return m
	}
	x, y := set(a), set(b)
	common, total := 0, 0
	for k, n := range x {
		common += min(n, y[k])
		total += n
	}
	for _, n := range y {
		total += n
	}
	if total == 0 {
		return 0
	}
	return 2 * float64(common) / float64(total)
}

func (g *pistas) closeFinal(r *Room) {
	g.ranking = nil
	for _, p := range r.Players() {
		if t, ok := g.answers[p.ID]; ok {
			g.ranking = append(g.ranking, psClose{p.ID, t, closeness(t, g.trio.W, g.trio.Alt)})
		}
	}
	slices.SortStableFunc(g.ranking, func(a, b psClose) int { return b.Score - a.Score })
	g.gained = map[string]int{}
	if len(g.ranking) > 0 && g.ranking[0].Score >= psMinClose {
		var top []string
		for _, c := range g.ranking {
			if c.Score == g.ranking[0].Score {
				top = append(top, c.Player)
			}
		}
		for _, id := range top {
			g.gained[id] = max(1, psBonus/len(top))
		}
		g.winner = top[0]
	}
	g.reveal(r)
}

func (g *pistas) Timeout(r *Room) {
	switch g.phase {
	case "reveal":
		g.nextRound(r)
	case "final":
		g.closeFinal(r)
	case "guess":
		g.guesses = append(g.guesses, psGuess{Team: g.turn, Player: g.reps[g.turn], Clue: g.clue})
		g.pass(r)
	}
}

func (g *pistas) Act(r *Room, p *Player, kind string, data json.RawMessage) error {
	var text string
	_ = json.Unmarshal(data, &text)
	team := g.teamOf(p.ID)
	switch kind {
	case "shuffle":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase != "teams" {
			return errors.New("os times só mudam antes da primeira rodada")
		}
		g.shuffle(r)
	case "go":
		if !r.controls(p) {
			return errHostOnly
		}
		if g.phase == "teams" {
			g.nextRound(r)
		}
	case "guess", "steal":
		if g.phase != "guess" {
			return nil
		}
		steal := kind == "steal"
		if team < 0 || p.ID != g.reps[team] {
			return errors.New("só o representante do time chuta nesta rodada")
		}
		if steal {
			if !g.opt.Powers || g.used[team]["steal"] {
				return errors.New("seu time não tem mais Roubar a vez")
			}
			if team == g.turn {
				return errors.New("já é a vez do seu time")
			}
		} else if team != g.turn {
			return errors.New("espere a vez do seu time")
		}
		text = tidy(text, 30)
		if fold(text) == "" {
			return errors.New("escreva um palpite")
		}
		if steal {
			g.used[team]["steal"] = true
		}
		if g.right(text) {
			g.win(r, team, p)
			return nil
		}
		g.guesses = append(g.guesses, psGuess{team, p.ID, text, g.clue, steal})
		if !steal {
			g.pass(r)
		}
	case "peek", "double":
		if g.phase != "guess" || team < 0 {
			return nil
		}
		if !g.opt.Powers || g.used[team][kind] {
			return errors.New("seu time já usou esse power-up")
		}
		if kind == "peek" {
			if g.clue >= 2 {
				return errors.New("já está na última pista")
			}
			g.peek[team] = g.clue + 1
		} else {
			g.double[team] = true
		}
		g.used[team][kind] = true
	case "final":
		if g.phase != "final" {
			return nil
		}
		if text = tidy(text, 30); fold(text) == "" {
			return errors.New("escreva um palpite")
		}
		g.answers[p.ID] = text
		if !slices.ContainsFunc(r.Players(), func(x *Player) bool { _, ok := g.answers[x.ID]; return x.online() && !ok }) {
			g.closeFinal(r)
		}
	case "pick": // modo por voz: o anfitriao diz quem acertou ("" = ninguem)
		if g.phase != "voice" {
			return nil
		}
		if !r.controls(p) {
			return errHostOnly
		}
		g.gained = map[string]int{}
		if x := r.byID(text); x != nil {
			g.gained[x.ID], g.winner = psBonus, x.ID
		}
		g.reveal(r)
	}
	return nil
}

func (g *pistas) Left(r *Room, p *Player) {
	if len(r.Players()) < 2 {
		r.Finish()
		return
	}
	if g.phase == "guess" && g.reps[g.turn] == p.ID {
		g.pass(r)
	}
}

type psView struct {
	Phase    string            `json:"phase"`
	Round    int               `json:"round"`
	Rounds   int               `json:"rounds"`
	Teams    [][]string        `json:"teams"`
	Score    []int             `json:"score"`
	Reps     []string          `json:"reps"`
	Turn     int               `json:"turn"`
	Clue     int               `json:"clue"`
	Clues    []string          `json:"clues"` // so as ja abertas
	Values   [3]int            `json:"values"`
	Worth    int               `json:"worth"`
	Cat      string            `json:"cat,omitempty"`
	Guesses  []psGuess         `json:"guesses"`
	Powers   bool              `json:"powers"`
	Used     []map[string]bool `json:"used,omitempty"`
	Double   []bool            `json:"double,omitempty"`
	Peek     string            `json:"peek,omitempty"` // pista extra, so para o time que pediu
	Final    string            `json:"final"`
	Answered []string          `json:"answered,omitempty"`
	Mine     string            `json:"mine,omitempty"`
	Ranking  []psClose         `json:"ranking,omitempty"`
	Word     string            `json:"word,omitempty"` // so na revelacao
	WinTeam  int               `json:"winTeam"`
	Winner   string            `json:"winner,omitempty"`
	Gained   map[string]int    `json:"gained,omitempty"`
}

func (g *pistas) View(r *Room, p *Player) any {
	v := psView{Phase: g.phase, Round: g.round, Rounds: g.opt.Rounds, Teams: g.teams, Score: g.score, Reps: g.reps, Turn: g.turn,
		Clue: g.clue, Clues: []string{}, Values: psValues, Worth: g.worth(g.turn), Cat: g.trio.Cat, Guesses: g.guesses, Powers: g.opt.Powers,
		Final: g.opt.Final, Ranking: g.ranking, WinTeam: g.winTeam, Winner: g.winner, Gained: g.gained}
	if v.Guesses == nil {
		v.Guesses = []psGuess{}
	}
	if g.phase == "teams" {
		v.Cat, v.Worth = "", psValues[0]
	} else {
		open := min(g.clue, 2)
		if g.phase == "reveal" {
			open = 2
		}
		if len(g.trio.Pistas) == 3 {
			v.Clues = slices.Clone(g.trio.Pistas[:open+1])
		}
	}
	if g.opt.Powers {
		v.Used, v.Double = g.used, g.double
	}
	if p != nil && g.phase == "guess" {
		if t := g.teamOf(p.ID); t >= 0 && g.peek[t] > g.clue && len(g.trio.Pistas) == 3 {
			v.Peek = g.trio.Pistas[g.peek[t]]
		}
	}
	for id := range g.answers {
		v.Answered = append(v.Answered, id)
	}
	slices.Sort(v.Answered)
	if p != nil {
		v.Mine = g.answers[p.ID]
	}
	if g.phase == "reveal" {
		v.Word = strings.ToUpper(g.trio.W)
	}
	return v
}
