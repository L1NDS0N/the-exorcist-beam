package games

import (
	"strings"
	"unicode"
)

var plain = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c", "ñ", "n",
)

// fold prepara um texto para comparar: minusculas, sem acento e so letras e
// numeros, com um espaco entre as palavras. "  Pão-de-Açúcar! " -> "pao de acucar".
func fold(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Mn, r): // acento solto (texto decomposto, comum no iPhone)
			return -1
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			return r
		}
		return ' '
	}, plain.Replace(strings.ToLower(s)))
	return strings.Join(strings.Fields(s), " ")
}

// tidy limpa o que a pessoa digitou para mostrar no telao.
func tidy(s string, limit int) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)), " ")
	if r := []rune(s); len(r) > limit {
		s = strings.TrimSpace(string(r[:limit]))
	}
	return s
}
