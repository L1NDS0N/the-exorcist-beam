package games

import (
	"strings"
	"unicode"
)

// Separacao silabica do pt-BR por regras (sem dicionario), suficiente para o Domino
// de Palavras: acerta a ultima silaba das palavras comuns. As silabas saem sem acento
// e em minusculas ("história" -> his, to, ri, a).

type sylUnit struct {
	text   string // ja sem acento
	vowel  bool
	strong bool // vogal com acento agudo/circunflexo (forca hiato: sa-ú-de)
	nasal  bool // ã / õ (ão, õe, ãe sao ditongos)
}

func isVowelRune(r rune) bool { return strings.ContainsRune("aeiouyáàâãéêíóôõúü", r) }

func plainRune(r rune) string { return fold(string(r)) }

// sylUnits quebra a palavra em vogais e consoantes, juntando os digrafos que nao
// se separam (ch, lh, nh, qu, gu antes de e/i).
func sylUnits(word string) []sylUnit {
	var w []rune
	for _, r := range strings.ToLower(word) {
		if unicode.IsLetter(r) {
			w = append(w, r)
		}
	}
	var out []sylUnit
	for i := 0; i < len(w); i++ {
		r := w[i]
		next := func(k int) rune {
			if i+k < len(w) {
				return w[i+k]
			}
			return 0
		}
		if isVowelRune(r) {
			out = append(out, sylUnit{text: plainRune(r), vowel: true,
				strong: strings.ContainsRune("áéíóúâêô", r), nasal: r == 'ã' || r == 'õ'})
			continue
		}
		switch {
		case r == 'q' && (next(1) == 'u' || next(1) == 'ü') && isVowelRune(next(2)),
			r == 'g' && (next(1) == 'u' || next(1) == 'ü') && strings.ContainsRune("eiéêí", next(2)):
			out = append(out, sylUnit{text: string(r) + "u"})
			i++
		case (r == 'c' || r == 'l' || r == 'n') && next(1) == 'h':
			out = append(out, sylUnit{text: string(r) + "h"})
			i++
		default:
			out = append(out, sylUnit{text: plainRune(r)})
		}
	}
	return out
}

// sylCluster: par de consoantes que comeca silaba junto (pr, bl, tr...).
func sylCluster(a, b string) bool {
	return len(a) == 1 && len(b) == 1 && strings.Contains("bcdfgkptv", a) && (b == "l" || b == "r") && !(a == "d" && b == "l")
}

// glide: i/u fraco que fecha ditongo com a vogal anterior (pai, meu, foi).
func sylJoins(prev, cur sylUnit) bool {
	if cur.strong || prev.text == cur.text {
		return false
	}
	if cur.text == "i" || cur.text == "u" {
		return true
	}
	return prev.nasal && (cur.text == "o" || cur.text == "e") // ão, õe, ãe
}

// syllables separa a palavra em silabas (sem acento, minusculas).
func syllables(word string) []string {
	us := sylUnits(word)
	// nucleos: indices [ini, fim) de cada grupo de vogais que forma uma silaba
	type span struct{ a, b int }
	var nuc []span
	for i := 0; i < len(us); i++ {
		if !us[i].vowel {
			continue
		}
		if n := len(nuc); n > 0 && nuc[n-1].b == i && nuc[n-1].b-nuc[n-1].a < 2 && sylJoins(us[i-1], us[i]) {
			nuc[n-1].b++
			continue
		}
		nuc = append(nuc, span{i, i + 1})
	}
	if len(nuc) == 0 {
		return []string{fold(word)}
	}
	// fronteiras: quantas consoantes entre dois nucleos vao para a silaba seguinte
	cut := make([]int, len(nuc)) // inicio de cada silaba
	cut[0] = 0
	for k := 1; k < len(nuc); k++ {
		a, b := nuc[k-1].b, nuc[k].a // consoantes em [a, b)
		switch n := b - a; {
		case n == 0:
			cut[k] = b
		case n == 1:
			cut[k] = a
		case sylCluster(us[b-2].text, us[b-1].text):
			cut[k] = b - 2
		default:
			cut[k] = b - 1
		}
	}
	out := make([]string, len(nuc))
	for k := range nuc {
		end := len(us)
		if k+1 < len(nuc) {
			end = cut[k+1]
		}
		var sb strings.Builder
		for _, u := range us[cut[k]:end] {
			sb.WriteString(u.text)
		}
		out[k] = sb.String()
	}
	return out
}

// dominoNeed: com o que a proxima palavra deve comecar. full = ultima silaba (se ela
// for so vogal, as duas ultimas: "história" -> "ria"); loose = a mesma sem a consoante
// ou a semivogal do fim, que tambem vale ("dor" -> "do", "mão" -> "ma"). loose "" =
// nao ha versao mais solta.
func dominoNeed(word string) (full, loose string) {
	s := syllables(word)
	full = s[len(s)-1]
	if len(s) > 1 && !strings.ContainsFunc(full, func(r rune) bool { return !isVowelRune(r) }) {
		full = s[len(s)-2] + full
	}
	l := []rune(full)
	for len(l) > 1 && !isVowelRune(l[len(l)-1]) {
		l = l[:len(l)-1]
	}
	if len(l) > 2 && isVowelRune(l[len(l)-1]) && isVowelRune(l[len(l)-2]) {
		l = l[:len(l)-1]
	}
	if string(l) != full && strings.ContainsFunc(string(l), isVowelRune) {
		loose = string(l)
	}
	return
}

// dominoFits: a palavra (ja sem acento) comeca como a anterior pede.
func dominoFits(prev, word string) bool {
	full, loose := dominoNeed(prev)
	w := strings.ReplaceAll(fold(word), " ", "")
	return strings.HasPrefix(w, full) || loose != "" && strings.HasPrefix(w, loose)
}
