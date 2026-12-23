package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestChatAntifloodEMudo(t *testing.T) {
	m, c := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana, tv := connect(t, r, pa), connect(t, r, nil)
	bia := guest(t, r, "Bia")
	for i := range 5 {
		bia.send(`{"type":"chat","text":"  oi   ` + strings.Repeat("x", i) + ` "}`)
	}
	s, errs := bia.last()
	if len(s.Chat) != 4 || s.Chat[0].Text != "oi" || len(errs) != 1 {
		t.Fatalf("antiflood: %+v %v", s.Chat, errs)
	}
	c.advance(10 * time.Second)
	bia.send(`{"type":"chat","text":"` + strings.Repeat("a", 300) + `"}`)
	if s, _ := tv.last(); len(s.Chat) != 5 || len([]rune(s.Chat[4].Text)) != chatMax {
		t.Fatalf("telao: %+v", s.Chat)
	}
	bia.send(`{"type":"mute","id":"p1"}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("convidado nao silencia")
	}
	ana.send(`{"type":"mute","id":"` + bia.p.ID + `"}`)
	bia.send(`{"type":"chat","text":"ei"}`)
	if _, errs := bia.last(); len(errs) != 1 || errs[0] != ErrMuted.Error() {
		t.Fatalf("mudo: %v", errs)
	}
}

func TestReacao(t *testing.T) {
	m, c := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana, tv := connect(t, r, pa), connect(t, r, nil)
	ana.last()
	tv.last()
	ana.send(`{"type":"react","kind":"img","url":"https://evil.example/x.webp"}`)
	ana.send(`{"type":"react","kind":"sound","url":"https://www.myinstants.com/media/sounds/movie_1.mp3","label":"BRUH"}`)
	ana.send(`{"type":"react","kind":"img","url":"https://fonts.gstatic.com/s/e/notoemoji/latest/1f602/512.webp"}`)
	var got []map[string]any
	for _, b := range tv.c.Drain() {
		var e map[string]any
		json.Unmarshal(b, &e)
		if e["type"] == "react" {
			got = append(got, e)
		}
	}
	if len(got) != 1 || got[0]["label"] != "BRUH" || got[0]["name"] != "ana" {
		t.Fatalf("reacoes: %+v", got)
	}
	if _, errs := ana.last(); len(errs) != 2 {
		t.Fatalf("erros: %v", errs)
	}
	c.advance(reactGap)
	ana.send(`{"type":"react","kind":"img","url":"https://api.memegen.link/images/buzz.webp"}`)
	if _, errs := ana.last(); len(errs) != 0 {
		t.Fatal(errs)
	}
	// as reacoes aceitas ficam no historico da sala (so a referencia); a recusada, nao
	r.mu.Lock()
	chat := slices.Clone(r.chat)
	r.mu.Unlock()
	if len(chat) != 2 || chat[0].Kind != "sound" || chat[0].Label != "BRUH" || chat[0].From != pa.ID ||
		chat[1].Kind != "img" || chat[1].URL != "https://api.memegen.link/images/buzz.webp" || chat[1].Text != "" {
		t.Fatalf("historico: %+v", chat)
	}
}

func TestReacaoRespeitaLimiteDoHistorico(t *testing.T) {
	m, c := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana := connect(t, r, pa)
	for i := 0; i < chatKeep+5; i++ {
		c.advance(reactGap)
		ana.send(`{"type":"react","kind":"img","url":"https://i.imgflip.com/x.jpg"}`)
	}
	r.mu.Lock()
	n := len(r.chat)
	r.mu.Unlock()
	if n != chatKeep {
		t.Fatalf("guardou %d", n)
	}
}

func TestIANaSala(t *testing.T) {
	m, _ := setup(t, "")
	r, _ := m.Create("ana")
	pa, _ := r.JoinUser("ana")
	ana, tv := connect(t, r, pa), connect(t, r, nil)
	bia := guest(t, r, "Bia")
	bia.send(`{"type":"ai","data":{"on":true}}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("so o anfitriao liga a IA")
	}
	ana.send(`{"type":"ai","data":{"on":true,"mood":"narrador"}}`)
	ana.send(`{"type":"start","game":"fake"}`)
	ana.send(`{"type":"as_ai","data":{"type":"act","kind":"ponto"}}`)
	ana.send(`{"type":"as_ai","data":{"type":"chat","text":"vou ganhar"}}`)
	s, errs := ana.last()
	if len(errs) != 0 || s.AIMood != "narrador" || len(s.Players) != 3 || !s.Players[2].AI || s.Players[2].Score != 1 || s.AIView != "segredo de IA" {
		t.Fatalf("ia: %+v %v", s, errs)
	}
	if s, _ := tv.last(); s.AIView != nil || s.Chat[0].From != s.AIID {
		t.Fatalf("telao nao ve o jogo da IA: %+v", s)
	}
	bia.send(`{"type":"as_ai","data":{"type":"chat","text":"x"}}`)
	if _, errs := bia.last(); len(errs) != 1 {
		t.Fatal("convidado nao fala pela IA")
	}
	ana.send(`{"type":"leave"}`)
	if r.host.AI {
		t.Fatal("a IA nao vira anfitria")
	}
	ana.send(`{"type":"lobby"}`)
	bia.send(`{"type":"ai","data":{"on":false}}`)
	if s, _ := bia.last(); len(s.Players) != 1 {
		t.Fatalf("desligar tira a IA: %+v", s.Players)
	}
}
