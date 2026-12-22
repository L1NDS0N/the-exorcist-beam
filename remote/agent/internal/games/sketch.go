package games

import (
	"encoding/json"
	"errors"
)

// Desenhos dos jogos de rabisco: tracos simplificados no navegador, coordenadas
// inteiras de 0 a 1000 (quadro quadrado). O projetor so valida e repassa.

const (
	sketchMaxPoints  = 2500 // pontos (pares x,y) por desenho
	sketchMaxStrokes = 300
	sketchSide       = 1000
	sketchColors     = 8
)

// Stroke e um traco: cor (indice da paleta), espessura (1 a 3) e pontos x,y,x,y...
type Stroke struct {
	C int   `json:"c"`
	W int   `json:"w"`
	P []int `json:"p"`
}

var errSketch = errors.New("desenho inválido")

// clean confere e ajusta um traco vindo do celular.
func (s *Stroke) clean() error {
	if len(s.P) < 2 || len(s.P)%2 != 0 {
		return errSketch
	}
	s.C, s.W = min(max(s.C, 0), sketchColors-1), min(max(s.W, 1), 3)
	for i, v := range s.P {
		s.P[i] = min(max(v, 0), sketchSide)
	}
	return nil
}

func sketchPoints(list []Stroke) int {
	n := 0
	for _, s := range list {
		n += len(s.P) / 2
	}
	return n
}

// parseSketch le um desenho inteiro (lista de tracos) e confere os limites.
func parseSketch(raw json.RawMessage) ([]Stroke, error) {
	var list []Stroke
	if json.Unmarshal(raw, &list) != nil || len(list) > sketchMaxStrokes {
		return nil, errSketch
	}
	for i := range list {
		if err := list[i].clean(); err != nil {
			return nil, err
		}
	}
	if sketchPoints(list) > sketchMaxPoints {
		return nil, errors.New("desenho grande demais; simplifique")
	}
	return list, nil
}
