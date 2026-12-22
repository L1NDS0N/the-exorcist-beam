package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// startGame abre uma sala com ana (anfitria) e convidados, e comeca o jogo id.
func startGame(t *testing.T, d Def, options string, guests ...string) (*clock, *Room, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", d)
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"` + d.ID + `","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r, ph, tv
}

func viewJSON(x *phone) string {
	x.r.mu.Lock()
	defer x.r.mu.Unlock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	return string(b)
}

// ---- naval battle royale ----

func TestRoyaleMarCompartilhadoETempestade(t *testing.T) {
	c, r, ph, tv := startGame(t, royaleDef(), `{"seconds":10}`, "bia", "caio")
	g := r.game.(*royale)
	if g.n != 9 || len(g.order) != 3 {
		t.Fatalf("mar %d com %d", g.n, len(g.order))
	}
	// frotas validas e sem sobrepor
	seen := map[[2]int]string{}
	for _, id := range g.order {
		for _, s := range g.ships[id] {
			for _, cell := range s.cells() {
				if !g.in(cell[0], cell[1]) || seen[cell] != "" {
					t.Fatal("frota invalida", id, cell)
				}
				seen[cell] = id
			}
		}
	}
	// o telao nunca ve frota; cada um ve so a sua
	if strings.Contains(viewJSON(tv), `"mine"`) {
		t.Fatal("telao viu frota")
	}
	ph[0].ok(t, "shuffle", nil)
	for _, x := range ph {
		x.ok(t, "ready", nil)
	}
	if g.phase != "battle" {
		t.Fatal("nao comecou a batalha", g.phase)
	}
	// frotas fixas longe da borda (a tempestade da rodada 4 so pega a borda)
	g.ships[ph[0].p.ID] = []nvShip{{1, 1, 3, false}, {1, 3, 2, false}}
	g.ships[ph[1].p.ID] = []nvShip{{5, 1, 3, false}, {6, 3, 2, true}}
	g.ships[ph[2].p.ID] = []nvShip{{2, 6, 3, false}, {6, 6, 2, false}}
	// nao pode atirar no proprio barco
	own := g.ships[ph[0].p.ID][0]
	ph[0].refused(t, "shoot", map[string]int{"x": own.X, "y": own.Y})
	// bia afunda a frota toda da caio, um tiro por rodada; os outros atiram na agua
	caio := ph[2].p.ID
	var targets [][2]int
	for _, s := range g.ships[caio] {
		targets = append(targets, s.cells()...)
	}
	water := func(by string) [2]int {
		for y := 0; y < g.n; y++ {
			for x := 0; x < g.n; x++ {
				if o, _ := g.owner(x, y); o == "" && !g.shot[y*g.n+x] && g.safe(x, y) && !slices.Contains(targets, [2]int{x, y}) {
					return [2]int{x, y}
				}
			}
		}
		t.Fatal("sem agua")
		return [2]int{}
	}
	for _, cell := range targets {
		if g.phase != "battle" {
			break
		}
		if _, out := g.out[caio]; out {
			break
		}
		w := water("")
		ph[1].ok(t, "shoot", map[string]int{"x": cell[0], "y": cell[1]})
		ph[0].ok(t, "shoot", map[string]int{"x": w[0], "y": w[1]})
		{
			w2 := water("")
			if _, out := g.out[caio]; !out {
				ph[2].ok(t, "shoot", map[string]int{"x": w2[0], "y": w2[1]})
			}
		}
	}
	if _, out := g.out[caio]; !out || g.by[caio] != ph[1].p.ID {
		t.Fatalf("caio devia ter afundado pela bia: %v %v", g.out, g.by)
	}
	if ph[1].p.Score < 1+3+ryElimBonus {
		t.Fatal("pontos da bia", ph[1].p.Score)
	}
	// a tempestade fecha e o jogo sempre acaba
	for i := 0; i < 200 && r.phase == playing; i++ {
		c.advance(11 * time.Second)
	}
	if r.phase != over || len(g.winner) == 0 {
		t.Fatal("nao acabou", r.phase, g.ring)
	}
	if g.ring == 0 {
		t.Fatal("a tempestade nao fechou")
	}
	for _, w := range g.winner {
		if r.byID(w).Score < ph[0].p.Score && r.byID(w).Score < ph[1].p.Score {
			t.Fatal("vencedor atras no placar")
		}
	}
}

func TestRoyaleMarLotadoESaida(t *testing.T) {
	names := []string{"b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}
	_, r, ph, _ := startGame(t, royaleDef(), `{}`, names...)
	g := r.game.(*royale)
	if g.n != 16 {
		t.Fatal("mar", g.n)
	}
	for _, id := range g.order {
		if len(g.ships[id]) != len(ryFleet) {
			t.Fatal("frota incompleta no mar lotado")
		}
	}
	for _, x := range ph[1:] {
		x.send(`{"type":"leave"}`)
	}
	if r.phase != over || g.winner[0] != ph[0].p.ID {
		t.Fatal("quem sobrou devia vencer")
	}
}

// ---- operacao fantasma ----

func fmStart(t *testing.T, n int) (*clock, *Room, *fantasma, map[string]*phone) {
	t.Helper()
	gs := []string{"bia", "caio", "duda", "edu", "fabi", "gil", "hugo", "iris", "juca", "kika", "leo"}[:n-1]
	c, r, ph, _ := startGame(t, fantasmaDef(), `{"medium":true}`, gs...)
	by := map[string]*phone{}
	for _, x := range ph {
		by[x.p.ID] = x
	}
	return c, r, r.game.(*fantasma), by
}

func TestFantasmaPapeisSecretos(t *testing.T) {
	_, r, g, by := fmStart(t, 7)
	if len(g.ghosts) != 2 || g.medium == "" || g.isGhost(g.medium) || !g.isGhost(g.clue) {
		t.Fatal("papeis", g.ghosts, g.medium, g.clue)
	}
	tv := connect(t, r, nil)
	if v := viewJSON(tv); strings.Contains(v, `"role"`) || strings.Contains(v, `"roles"`) || strings.Contains(v, `"friends"`) || strings.Contains(v, `"clue"`) {
		t.Fatal("telao viu segredo:", v)
	}
	for id, x := range by {
		var v fmView
		json.Unmarshal([]byte(viewJSON(x)), &v)
		switch {
		case g.isGhost(id):
			if v.Role != "fantasma" || len(v.Friends) != 1 || v.Clue != "" {
				t.Fatal("fantasma ve errado", v)
			}
		case id == g.medium:
			if v.Role != "medium" || v.Clue != g.clue || v.Friends != nil {
				t.Fatal("medium ve errado", v)
			}
		default:
			if v.Role != "equipe" || v.Friends != nil || v.Clue != "" {
				t.Fatal("equipe ve demais", v)
			}
		}
	}
}

// team monta uma equipe so de caca-fantasmas (ou com fantasma, se ghost).
func (g *fantasma) pickTeam(ghost bool) []string {
	var team []string
	if ghost {
		team = append(team, g.ghosts[0])
	}
	for _, id := range g.order {
		if len(team) < g.size() && !g.isGhost(id) {
			team = append(team, id)
		}
	}
	return team
}

func (g *fantasma) allVote(t *testing.T, by map[string]*phone, yes bool) {
	t.Helper()
	for _, id := range slices.Clone(g.order) {
		by[id].ok(t, "vote", yes)
	}
}

func TestFantasmaMissoesLanternaEPossessao(t *testing.T) {
	c, r, g, by := fmStart(t, 5)
	ghost := g.ghosts[0]
	// so o lider monta, com o tamanho certo
	other := slices.IndexFunc(g.order, func(id string) bool { return id != g.leaderID() })
	by[g.order[other]].refused(t, "team", g.pickTeam(false))
	by[g.leaderID()].refused(t, "team", g.order[:1])
	// 3 recusas seguidas = casa assombrada
	for range 3 {
		by[g.leaderID()].ok(t, "team", g.pickTeam(false))
		g.allVote(t, by, false)
	}
	if !slices.Equal(g.results, []string{"assombrada"}) || g.phase != "reveal" {
		t.Fatal("recusas", g.results, g.phase)
	}
	c.advance(fmReveal)
	// casa com fantasma: caca-fantasmas nao pode assombrar; o fantasma assombra
	by[g.leaderID()].ok(t, "team", g.pickTeam(true))
	g.allVote(t, by, true)
	for _, id := range g.team {
		if id != ghost {
			by[id].refused(t, "card", true)
			by[id].ok(t, "card", false)
		}
	}
	by[ghost].ok(t, "card", true)
	if g.results[1] != "assombrada" || g.haunts != 1 {
		t.Fatal("missao", g.results, g.haunts)
	}
	c.advance(fmReveal)
	// casa limpa -> lanterna para o lider seguinte
	by[g.leaderID()].ok(t, "team", g.pickTeam(true))
	g.allVote(t, by, true)
	for _, id := range g.team {
		by[id].ok(t, "card", false)
	}
	c.advance(fmReveal)
	if g.phase != "lamp" {
		t.Fatal("sem lanterna", g.phase)
	}
	lead := g.leaderID()
	target := g.prev[slices.IndexFunc(g.prev, func(id string) bool { return id != lead })]
	by[lead].ok(t, "lamp", target)
	var v fmView
	json.Unmarshal([]byte(viewJSON(by[lead])), &v)
	if _, ok := v.Seen[target]; !ok {
		t.Fatal("lanterna nao mostrou", v.Seen)
	}
	// mais duas limpas -> caca ao medium
	for range 2 {
		by[g.leaderID()].ok(t, "team", g.pickTeam(false))
		g.allVote(t, by, true)
		for _, id := range g.team {
			by[id].ok(t, "card", false)
		}
		c.advance(fmReveal)
		if g.phase == "lamp" {
			c.advance(fmLamp)
		}
	}
	if g.phase != "hunt" {
		t.Fatal("devia cacar o medium", g.phase, g.results)
	}
	notGhost := slices.IndexFunc(g.order, func(id string) bool { return !g.isGhost(id) })
	by[g.order[notGhost]].refused(t, "hunt", g.medium)
	by[ghost].ok(t, "hunt", g.medium)
	if r.phase != over || g.winner != "fantasmas" {
		t.Fatal("possessao", g.winner)
	}
	if r.winners[0] != ghost {
		t.Fatal("vencedores", r.winners)
	}
	json.Unmarshal([]byte(viewJSON(by[ghost])), &v)
	if len(v.Roles) != 5 {
		t.Fatal("papeis nao revelados no fim")
	}
}

func TestFantasmaTempoEsgotadoESaida(t *testing.T) {
	c, r, g, by := fmStart(t, 4)
	c.advance(fmTeam) // equipe sorteada
	if g.phase != "vote" || len(g.team) != 2 {
		t.Fatal(g.phase, g.team)
	}
	c.advance(fmVote) // calados aprovam
	if g.phase != "mission" {
		t.Fatal(g.phase)
	}
	c.advance(fmMission) // calados limpam
	if g.results[0] != "limpa" {
		t.Fatal(g.results)
	}
	by[g.ghosts[0]].send(`{"type":"leave"}`)
	if r.phase != over || g.winner != "equipe" {
		t.Fatal("ultimo fantasma saiu", g.winner)
	}
}

// ---- mestre de jogo ----

func TestMestreCapitulosPontosEFim(t *testing.T) {
	c, r, ph, tv := startGame(t, mestreDef(), `{"theme":"piratas","chapters":2,"seconds":30}`, "bia")
	g := r.game.(*mestre)
	ana, bia := ph[0], ph[1]
	bia.refused(t, "narrate", mgNarration{Text: "Era uma vez um navio.", Options: []string{"a", "b"}})
	ana.refused(t, "narrate", mgNarration{Text: "Curto"})
	ana.refused(t, "narrate", mgNarration{Text: "Era uma vez um navio pirata.", Options: []string{"so uma"}})
	bia.refused(t, "action", map[string]any{"text": "pular"})
	ana.ok(t, "narrate", mgNarration{Text: "Era uma vez um navio pirata.", Options: []string{"Subir no mastro", "Abrir o baú", "Abrir o baú"}})
	if g.phase != "act" || len(g.options) != 2 {
		t.Fatal(g.phase, g.options)
	}
	bia.refused(t, "action", map[string]any{"choice": 5})
	bia.ok(t, "action", map[string]any{"choice": 1})
	ana.ok(t, "action", map[string]any{"text": "Cantar uma música para o papagaio"})
	if g.phase != "narrate" || len(g.last) != 2 || g.chapter != 2 {
		t.Fatal("capitulo nao fechou", g.phase, g.last)
	}
	if !strings.Contains(viewJSON(tv), "papagaio") {
		t.Fatal("telao nao mostra as acoes")
	}
	ana.ok(t, "narrate", mgNarration{Text: "O papagaio adorou e contou o segredo.", Options: []string{"Seguir o mapa", "Dormir"},
		Points: map[string]int{ana.p.ID: 3, bia.p.ID: 99, "ninguem": 2}})
	if ana.p.Score != 3 || bia.p.Score != mgMaxPts {
		t.Fatal("pontos", ana.p.Score, bia.p.Score)
	}
	// ninguem age: o tempo fecha o capitulo; ninguem narra: entra o narrador de reserva
	c.advance(30 * time.Second)
	if g.phase != "narrate" || !g.final() {
		t.Fatal("devia pedir o final", g.phase)
	}
	c.advance(mgNarrate)
	if g.phase != "epilogue" || g.backup != 1 {
		t.Fatal("reserva", g.phase)
	}
	c.advance(mgEpilogue)
	if r.phase != over || r.winners[0] != ana.p.ID && r.winners[0] != bia.p.ID {
		t.Fatal("fim", r.phase, r.winners)
	}
}

func TestMestreOpcoes(t *testing.T) {
	d := mestreDef()
	if _, err := d.New(json.RawMessage(`{"theme":"marte"}`)); err == nil {
		t.Fatal("tema desconhecido passou")
	}
	g, _ := d.New(json.RawMessage(`{"chapters":50,"seconds":1}`))
	if o := g.(*mestre).opt; o.Chapters != 6 || o.Seconds != 20 {
		t.Fatal(o)
	}
}
