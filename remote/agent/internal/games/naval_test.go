package games

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func nvGame(t *testing.T, options string, guests ...string) (*clock, *naval, []*phone, *phone) {
	t.Helper()
	m, c := setup(t, "", navalDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p)}
	for _, n := range guests {
		ph = append(ph, guest(t, r, n))
	}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"naval","options":` + options + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return c, r.game.(*naval), ph, tv
}

func (x *phone) nv(t *testing.T) (v nvView, raw string) {
	t.Helper()
	x.last()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View) // o mesmo que vai pelo socket
	x.r.mu.Unlock()
	if json.Unmarshal(b, &v); v.Phase == "" {
		t.Fatalf("sem estado: %s", b)
	}
	return v, string(b)
}

func (x *phone) ok(t *testing.T, kind string, data any) {
	t.Helper()
	x.last()
	x.act(kind, data)
	if _, errs := x.last(); len(errs) != 0 {
		t.Fatalf("%s %v: %v", kind, data, errs)
	}
}

// frota do modo rapido (6x6: 3, 2, 2) sempre no mesmo lugar
var nvFleet = []nvShip{{0, 0, 3, false}, {0, 2, 2, true}, {5, 4, 2, true}}

func TestNavalPosicionamento(t *testing.T) {
	_, g, ph, _ := nvGame(t, `{"mode":"duelo","size":"rapido"}`, "bia")
	ana := ph[0]
	for _, bad := range [][]nvShip{
		{{0, 0, 3, false}, {0, 2, 2, true}},                   // falta navio
		{{0, 0, 3, false}, {0, 2, 2, true}, {0, 4, 3, false}}, // tamanho errado
		{{4, 0, 3, false}, {0, 2, 2, true}, {5, 4, 2, true}},  // sai pela direita
		{{0, 0, 3, false}, {0, 5, 2, true}, {5, 4, 2, true}},  // sai por baixo
		{{0, 0, 3, false}, {1, 0, 2, true}, {5, 4, 2, true}},  // um em cima do outro
		{{-1, 0, 3, false}, {0, 2, 2, true}, {5, 4, 2, true}}, // negativo
	} {
		ana.refused(t, "place", bad)
	}
	ana.ok(t, "place", nvFleet)
	ana.ok(t, "place", nvFleet) // pode mudar enquanto o outro nao termina
	if g.phase != "place" {
		t.Fatal("comecou sem a Bia")
	}
	ana.refused(t, "shoot", nvAim{ph[1].p.ID, 0, 0})
	for range 200 {
		if err := g.checkFleet(g.randomFleet()); err != nil {
			t.Fatal("frota aleatoria invalida:", err)
		}
	}
}

func TestNavalDuelo(t *testing.T) {
	c, g, ph, tv := nvGame(t, `{"mode":"duelo","size":"rapido","seconds":20}`, "bia", "caio")
	ana, bia, caio := ph[0], ph[1], ph[2]
	caio.refused(t, "place", nvFleet) // so os dois primeiros jogam
	ana.ok(t, "place", nvFleet)
	bia.ok(t, "place", []nvShip{{3, 5, 3, false}, {0, 0, 2, false}, {5, 0, 2, true}})
	if g.phase != "battle" || g.turn != ana.p.ID {
		t.Fatalf("batalha: %s %s", g.phase, g.turn)
	}

	// ninguem ve os navios do outro
	if v, raw := bia.nv(t); len(v.Mine) != 3 || v.Mine[0].X != 3 || strings.Contains(raw, `"x":0,"y":0,"len":3`) {
		t.Fatalf("bia: %s", raw)
	}
	if v, raw := tv.nv(t); v.Mine != nil || strings.Contains(raw, `"len"`) {
		t.Fatalf("telao viu navios: %s", raw)
	}

	bia.refused(t, "shoot", nvAim{ana.p.ID, 0, 0}) // nao e a vez dela
	ana.refused(t, "shoot", nvAim{ana.p.ID, 0, 0}) // em si mesma
	ana.refused(t, "shoot", nvAim{bia.p.ID, 6, 0}) // fora
	ana.ok(t, "shoot", nvAim{bia.p.ID, 0, 0})      // fogo
	if g.last[0].Res != "fogo" || g.turn != bia.p.ID || ana.p.Score != 1 {
		t.Fatalf("fogo: %+v %s %d", g.last, g.turn, ana.p.Score)
	}
	bia.ok(t, "shoot", nvAim{ana.p.ID, 5, 0}) // agua
	ana.refused(t, "shoot", nvAim{bia.p.ID, 0, 0})
	ana.ok(t, "shoot", nvAim{bia.p.ID, 1, 0}) // afundou
	if g.last[0].Res != "afundou" || ana.p.Score != 4 {
		t.Fatalf("afundou: %+v %d", g.last, ana.p.Score)
	}
	if v, _ := tv.nv(t); v.Boards[1].Grid[:2] != "##" || v.Boards[1].Afloat != 2 || v.Boards[0].Grid[5] != 'o' {
		t.Fatalf("mapa: %+v", v.Boards)
	}
	c.advance(20 * time.Second) // bia perde a vez
	if g.turn != ana.p.ID {
		t.Fatal("tempo esgotado deveria passar a vez")
	}
	shots := [][2]int{{5, 0}, {5, 1}, {3, 5}, {4, 5}, {5, 5}}
	for i, s := range shots {
		ana.ok(t, "shoot", nvAim{bia.p.ID, s[0], s[1]})
		if i < len(shots)-1 {
			bia.ok(t, "shoot", nvAim{ana.p.ID, 0, 5 - i})
		}
	}
	s, _ := tv.last()
	if s.Phase != over || len(s.Winners) != 1 || s.Winners[0] != ana.p.ID {
		t.Fatalf("fim: %+v", s)
	}
	if ana.p.Score <= bia.p.Score {
		t.Fatal("quem vence fica na frente")
	}
}

func TestNavalTodosContraTodos(t *testing.T) {
	m, _ := setup(t, "", navalDef())
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ana := connect(t, r, p)
	bia := guest(t, r, "bia")
	ana.send(`{"type":"start","game":"naval","options":{"mode":"todos"}}`)
	if _, errs := ana.last(); len(errs) != 1 {
		t.Fatal("todos contra todos precisa de 3")
	}

	c, g, ph, tv := nvGame(t, `{"mode":"todos","seconds":15}`, "bia", "caio", "duda")
	_ = bia
	ana, bia, caio, duda := ph[0], ph[1], ph[2], ph[3]
	fleet := []nvShip{{0, 0, 3, false}, {0, 1, 2, false}, {0, 2, 2, false}}
	for _, x := range ph[:3] {
		x.ok(t, "place", fleet)
	}
	c.advance(nvPlace) // duda nao posicionou: frota aleatoria
	if g.phase != "battle" || len(g.boards[duda.p.ID].ships) != 3 {
		t.Fatal("frota aleatoria no fim do tempo")
	}
	v, raw := tv.nv(t)
	if len(v.Boards) != 4 || v.Boards[0].Corners == nil || strings.Contains(raw, `"len"`) {
		t.Fatalf("telao: %s", raw)
	}

	// todos atiram juntos; os tiros so saem quando todos miraram
	ana.ok(t, "shoot", nvAim{bia.p.ID, 0, 0})
	if a, _ := bia.nv(t); a.Aim != nil {
		t.Fatal("a mira dos outros nao aparece")
	}
	bia.ok(t, "shoot", nvAim{caio.p.ID, 5, 3})
	caio.ok(t, "shoot", nvAim{bia.p.ID, 1, 0})
	if len(g.last) != 0 {
		t.Fatal("atirou antes de todos mirarem")
	}
	duda.ok(t, "shoot", nvAim{bia.p.ID, 2, 0})
	if len(g.last) != 4 || g.round != 2 || g.last[3].Res != "afundou" {
		t.Fatalf("rodada: %+v", g.last)
	}
	// rodadas: so a duda nao mira e o tempo resolve
	kill := func(target *phone, shooter *phone) {
		for _, s := range [][2]int{{0, 0}, {1, 0}, {2, 0}, {0, 1}, {1, 1}, {0, 2}, {1, 2}} {
			if g.boards[target.p.ID].out || g.boards[target.p.ID].shot[s[1]*6+s[0]] {
				continue
			}
			shooter.ok(t, "shoot", nvAim{target.p.ID, s[0], s[1]})
			c.advance(15 * time.Second)
		}
	}
	kill(bia, ana)
	if !g.boards[bia.p.ID].out {
		t.Fatal("bia deveria estar fora")
	}
	bia.refused(t, "shoot", nvAim{ana.p.ID, 3, 3})
	kill(caio, ana)
	for y := range 4 {
		for x := range 6 {
			if g.boards[duda.p.ID].out {
				break
			}
			if !g.boards[duda.p.ID].shot[y*6+x] {
				ana.ok(t, "shoot", nvAim{duda.p.ID, x, y})
				c.advance(15 * time.Second)
			}
		}
	}
	tv.last() // o telao nao leu nada ate aqui: a fila dele encheu
	tv.r.mu.Lock()
	s := tv.r.snapshotLocked(nil)
	tv.r.mu.Unlock()
	if s.Phase != over || len(s.Winners) != 1 || s.Winners[0] != ana.p.ID {
		t.Fatalf("fim: %+v", s)
	}
}

func TestNavalSaiuNoMeio(t *testing.T) {
	_, _, ph, tv := nvGame(t, `{"mode":"duelo","size":"rapido"}`, "bia")
	ph[0].ok(t, "place", nvFleet)
	ph[1].send(`{"type":"leave"}`)
	if s, _ := tv.last(); s.Phase != over || s.Winners[0] != ph[0].p.ID {
		t.Fatalf("quem ficou vence: %+v", s)
	}
}

func TestPoligono(t *testing.T) {
	for n := 3; n <= nvMaxAll; n++ {
		sec := sectors(n)
		if len(sec) != n {
			t.Fatal(n)
		}
		edge := 2 * math.Sin(math.Pi/float64(n))
		for k, s := range sec {
			for i, pt := range s {
				want := 1.0
				if i >= 2 {
					want = nvInner
				}
				if r := math.Hypot(pt[0], pt[1]); math.Abs(r-want) > 1e-3 {
					t.Fatalf("n=%d setor %d canto %d fora do raio: %v", n, k, i, r)
				}
			}
			if l := math.Hypot(s[1][0]-s[0][0], s[1][1]-s[0][1]); math.Abs(l-edge) > 1e-3 {
				t.Fatalf("n=%d lado irregular: %v", n, l)
			}
			next := sec[(k+1)%n] // setores vizinhos dividem a divisa
			if s[1] != next[0] || s[2] != next[3] {
				t.Fatalf("n=%d setores %d e %d nao encostam", n, k, k+1)
			}
		}
		if n == 4 && (sec[0][0][1] != sec[0][1][1] || sec[0][0][1] >= 0) {
			t.Fatalf("quadrado: o setor 0 deveria ser o lado de cima: %v", sec[0])
		}
	}
}
