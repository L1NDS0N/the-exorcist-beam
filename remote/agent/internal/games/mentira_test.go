package games

import (
	"encoding/json"
	"slices"
	"testing"
)

func (x *phone) mt(t *testing.T) (v mtView) {
	t.Helper()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	x.r.mu.Unlock()
	x.last()
	json.Unmarshal(b, &v)
	return
}

func (x *phone) qf(t *testing.T) (v qfView) {
	t.Helper()
	x.r.mu.Lock()
	b, _ := json.Marshal(x.r.snapshotLocked(x.p).View)
	x.r.mu.Unlock()
	x.last()
	json.Unmarshal(b, &v)
	return
}

func threeRoom(t *testing.T, game, opts string, defs ...Def) ([]*phone, *phone) {
	t.Helper()
	m, _ := setup(t, "", defs...)
	r, _ := m.Create("ana")
	p, _ := r.JoinUser("ana")
	ph := []*phone{connect(t, r, p), guest(t, r, "bia"), guest(t, r, "caio")}
	tv := connect(t, r, nil)
	ph[0].send(`{"type":"start","game":"` + game + `","options":` + opts + `}`)
	if _, errs := ph[0].last(); errs != nil {
		t.Fatal(errs)
	}
	return ph, tv
}

func TestMentiraPalavra(t *testing.T) {
	ph, tv := threeRoom(t, "mentira", `{"rounds":1,"kinds":["palavra"],"items":[{"kind":"palavra","q":"arrebol","a":"Cor do céu no pôr do sol."}]}`, mentiraDef())
	ana, bia, caio := ph[0], ph[1], ph[2]
	if v := tv.mt(t); v.Prompt != "arrebol" || v.Phase != "write" {
		t.Fatalf("inicio %+v", v)
	}
	ana.act("write", "Um tipo de peixe")
	bia.act("write", "um tipo de peixe!")
	caio.act("write", "Dança de roda")
	v := tv.mt(t)
	if v.Phase != "vote" || len(v.Entries) != 4 || v.Answer != "" {
		t.Fatalf("votacao %+v", v)
	}
	idx := func(v mtView, s string) int { return slices.IndexFunc(v.Entries, func(c mtCard) bool { return c.Text == s }) }
	bia.refused(t, "merge", []int{idx(v, "Um tipo de peixe"), idx(v, "um tipo de peixe!")})
	ana.act("merge", []int{idx(v, "Um tipo de peixe"), idx(v, "um tipo de peixe!")})
	v = tv.mt(t)
	if len(v.Entries) != 3 {
		t.Fatalf("merge %+v", v)
	}
	real := idx(v, "Cor do céu no pôr do sol.")
	ana.refused(t, "vote", idx(v, "Um tipo de peixe"))
	ana.act("vote", real)
	bia.act("vote", real)
	caio.act("vote", idx(v, "Um tipo de peixe"))
	v = tv.mt(t)
	if v.Phase != "reveal" || v.Answer == "" || v.Gained[ana.p.ID] != 3 || v.Gained[bia.p.ID] != 3 || v.Gained[caio.p.ID] != 0 {
		t.Fatalf("pontos %+v", v)
	}
}

func TestMentiraVerdades(t *testing.T) {
	ph, tv := threeRoom(t, "mentira", `{"rounds":1,"kinds":["verdades"]}`, mentiraDef())
	for i, x := range ph {
		x.act("facts", map[string]any{"facts": []string{"a", "b", "c"}, "lie": i})
	}
	v := tv.mt(t)
	if v.Phase != "vote" || v.Subject == "" || len(v.Entries) != 3 {
		t.Fatalf("verdades %+v", v)
	}
	for _, x := range ph {
		if x.p.ID != v.Subject {
			x.act("vote", 0)
		}
	}
	if v = tv.mt(t); v.Phase != "reveal" {
		t.Fatalf("revela %+v", v)
	}
}

func TestQuemFamilia(t *testing.T) {
	ph, tv := threeRoom(t, "quemfamilia", `{"rounds":1,"prompts":["Quem ronca?"],"extra":["Vovó"]}`, quemFamiliaDef())
	ana, bia, caio := ph[0], ph[1], ph[2]
	if v := tv.qf(t); v.Prompt != "Quem ronca?" || len(v.Extra) != 1 {
		t.Fatalf("inicio %+v", v)
	}
	ana.act("vote", "x:0")
	bia.act("vote", "x:0")
	caio.act("vote", ana.p.ID)
	bia.refused(t, "voteFor", map[string]string{"as": "x:0", "t": "x:0"})
	ana.act("voteFor", map[string]string{"as": "x:0", "t": caio.p.ID})
	v := tv.qf(t)
	if v.Phase != "reveal" || !slices.Equal(v.Top, []string{"x:0"}) || v.Gained[ana.p.ID] != 1 || v.Gained[caio.p.ID] != 0 {
		t.Fatalf("resultado %+v", v)
	}
}
