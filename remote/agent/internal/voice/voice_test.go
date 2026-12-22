package voice

import (
	"errors"
	"testing"
)

var installed = []App{
	{"com.amazon.amazonvideo.livingroom", "Prime Video"},
	{"com.amazon.kids", "Prime Video Kids"},
	{"com.netflix.ninja", "Netflix"},
	{"com.google.android.youtube.tv", "YouTube"},
}

func TestParse(t *testing.T) {
	cases := map[string]Intent{
		"Abrir Prime":            {Kind: Open, Package: "com.amazon.amazonvideo.livingroom", Label: "Prime Video"},
		"abre o netflix":         {Kind: Open, Package: "com.netflix.ninja", Label: "Netflix"},
		"abrir o app do YouTube": {Kind: Open, Package: "com.google.android.youtube.tv", Label: "YouTube"},
		"volume 30":              {Kind: Volume, Level: 30},
		"Volume em 50%":          {Kind: Volume, Level: 50},
		"volume para 150":        {Kind: Volume, Level: 100},
		"aumentar o volume":      {Kind: Key, Key: "volup", Times: 3},
		"abaixa o som":           {Kind: Key, Key: "voldown", Times: 3},
		"Pausar.":                {Kind: Key, Key: "pause", Times: 1},
		"continuar":              {Kind: Key, Key: "playpause", Times: 1},
		"voltar":                 {Kind: Key, Key: "back", Times: 1},
		"tela inicial":           {Kind: Key, Key: "home", Times: 1},
		"Início":                 {Kind: Key, Key: "home", Times: 1},
		"apagar a luz":           {Kind: Key, Key: "sleep", Times: 1},
		"digitar Ação e Reação":  {Kind: Text, Text: "Ação e Reação"},
		"pesquisar por the boys": {Kind: Text, Text: "the boys"},
	}
	for in, want := range cases {
		got, err := Parse(in, installed)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", in, got, err, want)
		}
	}
}

func TestParseApp(t *testing.T) {
	if _, err := Parse("abrir disney", installed); !errors.Is(err, ErrNoApp) {
		t.Fatalf("esperava ErrNoApp, got %v", err)
	}
	if got, _ := Parse("abrir prime video kids", installed); got.Package != "com.amazon.kids" {
		t.Fatalf("nome exato deve ganhar: %+v", got)
	}
}

func TestParseNaoEntendeu(t *testing.T) {
	for _, in := range []string{"", "   ", "qual a previsão do tempo", "volume"} {
		if _, err := Parse(in, installed); !errors.Is(err, ErrNotUnderstood) {
			t.Errorf("Parse(%q): esperava ErrNotUnderstood, got %v", in, err)
		}
	}
}
