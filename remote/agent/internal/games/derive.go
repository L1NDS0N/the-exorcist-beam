package games

import (
	"slices"
	"strings"
)

// Sufixos comuns do portugues, sem acento. So precisam aproximar parentes
// ("gatinho" de "gato"); na duvida, o dealer escolhe outra dica.
var suffixes = []string{
	"amento", "imento", "issimo", "issima", "zinho", "zinha", "adora", "edora", "idade", "ismo",
	"inho", "inha", "dade", "agem", "aria", "eria", "ario", "eiro", "eira", "ista", "ebre", "ante", "ente",
	"ador", "edor", "idor", "ando", "endo", "indo", "oso", "osa", "ico", "ica", "ado", "ada", "ido", "ida", "zao", "ona",
	"ar", "er", "ir", "ao", "a", "e", "i", "o",
}

// singular desfaz o plural mais comum (texto ja normalizado por fold).
func singular(s string) string {
	for _, p := range [][2]string{{"oes", "ao"}, {"aes", "ao"}, {"ns", "m"}, {"ais", "al"}, {"eis", "el"}, {"ois", "ol"}, {"res", "r"}, {"zes", "z"}, {"s", ""}} {
		if r, ok := strings.CutSuffix(s, p[0]); ok && len(r+p[1]) >= 2 {
			return r + p[1]
		}
	}
	return s
}

func stem(s string) string {
	s = singular(s)
	for _, x := range suffixes {
		if r, ok := strings.CutSuffix(s, x); ok && len(r) >= 3 {
			return r
		}
	}
	return s
}

// derived diz se a dica e a propria palavra, contem ela, esta dentro dela ou
// parece da mesma familia.
func derived(clue, word string) bool {
	clue = fold(clue)
	parts := append(strings.Fields(clue), strings.ReplaceAll(clue, " ", ""))
	word = fold(word)
	targets := append(strings.Fields(word), strings.ReplaceAll(word, " ", ""))
	targets = slices.DeleteFunc(targets, func(w string) bool { return len(w) < 3 }) // "de", "da"
	for _, c := range parts {
		for _, w := range targets {
			if c == w || strings.Contains(c, w) || len(c) >= 4 && strings.Contains(w, c) {
				return true
			}
			if a, b := stem(c), stem(w); len(a) >= 3 && a == b {
				return true
			}
			n := 0
			for n < len(c) && n < len(w) && c[n] == w[n] {
				n++
			}
			if n >= 4 && n*3 > min(len(c), len(w))*2 { // felicidade x feliz
				return true
			}
		}
	}
	return false
}

// sameWord compara um palpite sem ligar para acento, maiuscula, hifen ou plural.
func sameWord(guess, word string) bool {
	key := func(s string) string { return singular(strings.ReplaceAll(fold(s), " ", "")) }
	g := key(guess)
	return g != "" && g == key(word)
}
