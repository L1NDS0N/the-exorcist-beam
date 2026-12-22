package games

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Todo jogo do catalogo declara modos e regras, e o "Comecar" com os padroes funciona.
func TestSetupDefaultsStartEveryGame(t *testing.T) {
	for _, d := range Catalog {
		if len(d.Modes) == 0 || !d.HasMode(ModeOwn) {
			t.Errorf("%s: sem modos", d.ID)
		}
		if _, ok := setups[d.ID]; !ok {
			t.Errorf("%s: sem configuração em setups", d.ID)
			continue
		}
		if len(d.Rules) == 0 {
			t.Errorf("%s: sem regras", d.ID)
		}
		keys := map[string]bool{}
		for _, o := range d.Options {
			if o.Key == "" || o.Label == "" || keys[o.Key] {
				t.Errorf("%s: opção inválida ou repetida %q", d.ID, o.Key)
			}
			keys[o.Key] = true
			if !slices.Contains([]string{"choice", "toggle", "multi", "list", "text", "line"}, o.Type) {
				t.Errorf("%s.%s: tipo %q", d.ID, o.Key, o.Type)
			}
			if o.Type == "choice" && o.Source == "" && !slices.ContainsFunc(o.Choices, func(c Choice) bool { return c.Value == o.Default }) {
				t.Errorf("%s.%s: padrão %v fora da lista", d.ID, o.Key, o.Default)
			}
		}
		if len(d.Options) == 0 {
			continue // formulário próprio no celular
		}
		raw, _ := json.Marshal(d.Defaults())
		if _, err := d.New(raw); err != nil {
			t.Errorf("%s: padrões recusados: %v", d.ID, err)
		}
	}
}

// Cada opção da lista vale para o jogo (nenhuma é recusada pelo New).
func TestSetupEveryChoiceAccepted(t *testing.T) {
	for _, d := range Catalog {
		for _, o := range d.Options {
			for _, c := range o.Choices {
				v := d.Defaults()
				v[o.Key] = c.Value
				if c.Value == "web" {
					continue // o navegador troca por cartas (prepare) antes de mandar
				}
				if c.Value == "meu" {
					v["words"] = "um\ndois\ntres\nquatro\ncinco\nseis\nsete"
					if d.ID == "bingo" {
						continue // pede 30 itens
					}
				}
				raw, _ := json.Marshal(v)
				if _, err := d.New(raw); err != nil {
					t.Errorf("%s.%s=%v: %v", d.ID, o.Key, c.Value, err)
				}
			}
		}
	}
}

func setupRoom(t *testing.T) (*Room, *Player) {
	t.Helper()
	m, _ := setup(t, "", Catalog...)
	r, _ := m.Create("ana")
	return r, r.host
}

func TestManualPlayersCountAndModes(t *testing.T) {
	r, host := setupRoom(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.manualLocked(json.RawMessage(`{"name":"Vó Lourdes","emoji":"👵","color":"#f80"}`)); err != nil {
		t.Fatal(err)
	}
	if err := r.manualLocked(json.RawMessage(`{"name":"vó lourdes"}`)); err != ErrNickTaken {
		t.Fatalf("nome repetido: %v", err)
	}
	vo := r.players[1]
	if !vo.Manual || vo.Emoji != "👵" || vo.online() {
		t.Fatalf("manual: %+v", vo)
	}
	// conta no minimo: Megasenha (2) comeca com o anfitriao + a vó
	if err := r.startLocked("megasenha", nil); err != nil {
		t.Fatal(err)
	}
	if !vo.Acts || !vo.online() {
		t.Fatal("megasenha aceita celular revezando")
	}
	s := r.snapshotLocked(host)
	if len(s.Seats) != 1 || s.Seats[0].ID != vo.ID {
		t.Fatalf("o anfitrião segura o celular da vó: %+v", s.Seats)
	}
	if !s.Players[1].Manual {
		t.Fatal("telas sabem quem está sem celular")
	}
	r.StopTimer()
	r.phase, r.game, r.def = lobby, nil, nil
	// jogo de segredos simultaneos: recusa
	r.manualLocked(json.RawMessage(`{"name":"Tio"}`))
	r.manualLocked(json.RawMessage(`{"name":"Bia"}`))
	if err := r.startLocked("detetive", nil); err == nil || !strings.Contains(err.Error(), "próprio celular") {
		t.Fatalf("detetive com jogador sem celular: %v", err)
	}
}

func TestSharedPhoneActsAndAdjust(t *testing.T) {
	r, host := setupRoom(t)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.manualLocked(json.RawMessage(`{"name":"Vó"}`))
	bia := r.addLocked("bia", false)
	vo := r.players[1]
	if err := r.seatLocked(vo.ID, json.RawMessage(`"`+bia.ID+`"`)); err != nil {
		t.Fatal(err)
	}
	if r.holderOf(vo) != host {
		t.Fatal("bia desconectada: o anfitrião segura")
	}
	if err := r.startLocked("quiz", nil); err != nil {
		t.Fatal(err)
	}
	if vo.Acts {
		t.Fatal("quiz: só o anfitrião marca")
	}
	if err := r.asLocked(host, vo.ID, "answer", json.RawMessage(`"x"`)); err == nil {
		t.Fatal("quiz não deixa jogar pela vó")
	}
	if err := r.adjustLocked(host, vo.ID, json.RawMessage(`{"delta":1,"why":"perto"}`)); err != nil {
		t.Fatal(err)
	}
	if vo.Score != 1 || !strings.Contains(r.chat[len(r.chat)-1].Text, "mais perto") {
		t.Fatalf("mais perto: %d %+v", vo.Score, r.chat)
	}
	r.adjustLocked(host, vo.ID, json.RawMessage(`{"delta":-3,"why":"recusa"}`))
	if vo.Score != 0 {
		t.Fatal("placar não fica negativo")
	}
	if err := r.adjustLocked(host, vo.ID, json.RawMessage(`{"delta":9}`)); err == nil {
		t.Fatal("limite do ajuste")
	}
}

func TestOnlyHostAdjusts(t *testing.T) {
	r, _ := setupRoom(t)
	bia := guest(t, r, "bia")
	r.mu.Lock()
	r.startLocked("quiz", nil)
	r.mu.Unlock()
	bia.send(`{"type":"adjust","id":"` + bia.p.ID + `","data":{"delta":5}}`)
	if _, errs := bia.last(); bia.p.Score != 0 || len(errs) == 0 {
		t.Fatal("convidado não se dá pontos")
	}
}
