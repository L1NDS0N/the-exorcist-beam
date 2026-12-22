package games

import (
	"strings"
	"testing"
)

func TestSilabas(t *testing.T) {
	for w, want := range map[string]string{
		"casa": "ca-sa", "história": "his-to-ri-a", "pássaro": "pas-sa-ro", "carro": "car-ro",
		"chave": "cha-ve", "palhaço": "pa-lha-co", "prato": "pra-to", "limão": "li-mao",
		"queijo": "quei-jo", "guerra": "guer-ra", "abraço": "a-bra-co", "ritmo": "rit-mo",
		"computador": "com-pu-ta-dor", "praia": "prai-a", "saúde": "sa-u-de", "transporte": "trans-por-te",
		"banana": "ba-na-na", "escola": "es-co-la", "flor": "flor", "pão": "pao", "aquário": "a-qua-ri-o",
		"girafa": "gi-ra-fa", "piano": "pi-a-no", "caixa": "cai-xa", "mãe": "mae", "leões": "le-oes",
		"Pão-de-Açúcar": "pao-de-a-cu-car", "cachorro": "ca-chor-ro", "atleta": "a-tle-ta",
	} {
		if got := strings.Join(syllables(w), "-"); got != want {
			t.Errorf("%s: %s, queria %s", w, got, want)
		}
	}
}

func TestDominoNeed(t *testing.T) {
	for w, want := range map[string][2]string{
		"casa": {"sa", ""}, "história": {"ria", "ri"}, "computador": {"dor", "do"},
		"limão": {"mao", "ma"}, "queijo": {"jo", ""}, "flor": {"flor", "flo"},
	} {
		if f, l := dominoNeed(w); f != want[0] || l != want[1] {
			t.Errorf("%s: %q %q, queria %q", w, f, l, want)
		}
	}
	for _, c := range []struct {
		prev, w string
		ok      bool
	}{{"casa", "sapato", true}, {"casa", "Sábado", true}, {"casa", "bola", false},
		{"limão", "maçã", true}, {"limão", "mãozinha", true}, {"computador", "dominó", true}, {"computador", "dorminhoco", true}} {
		if dominoFits(c.prev, c.w) != c.ok {
			t.Errorf("%s -> %s: queria %v", c.prev, c.w, c.ok)
		}
	}
}
