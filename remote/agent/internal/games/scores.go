package games

import (
	"cmp"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

// maxRanked limita o arquivo: alem disso, saem os convidados que nao jogam ha mais tempo.
const maxRanked = 200

// Rank e a linha de uma pessoa no ranking da familia.
type Rank struct {
	Name    string    `json:"name"`
	Guest   bool      `json:"guest,omitempty"`
	Points  int       `json:"points"`
	Wins    int       `json:"wins"`
	Matches int       `json:"matches"`
	Last    time.Time `json:"last"`
	// Games: o mesmo placar por jogo (id do jogo). Partidas de antes disso ficam so no total.
	Games map[string]*GameStat `json:"games,omitempty"`
}

// GameStat e o placar de uma pessoa em um jogo.
type GameStat struct {
	Points  int `json:"points"`
	Wins    int `json:"wins"`
	Matches int `json:"matches"`
}

// Result e o que uma pessoa fez em uma partida.
type Result struct {
	Game   string
	Name   string
	Guest  bool
	Points int
	Won    bool
}

// Scores e o placar persistente (games.json).
type Scores struct {
	path string
	mu   sync.Mutex
	list []*Rank
}

type scoresFile struct {
	Players []*Rank `json:"players"`
}

func loadScores(path string) *Scores {
	s := &Scores{path: path}
	if b, err := os.ReadFile(path); err == nil {
		var f scoresFile
		if json.Unmarshal(b, &f) == nil {
			s.list = slices.DeleteFunc(f.Players, func(r *Rank) bool { return r == nil })
		} else {
			_ = os.Rename(path, path+".corrompido") // nao apaga o placar da familia por cima
		}
	}
	return s
}

// Add soma o resultado de uma partida e grava.
func (s *Scores) Add(now time.Time, res []Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range res {
		i := slices.IndexFunc(s.list, func(r *Rank) bool {
			return r.Guest == x.Guest && (r.Name == x.Name || x.Guest && strings.EqualFold(r.Name, x.Name))
		})
		if i < 0 {
			s.list = append(s.list, &Rank{Name: x.Name, Guest: x.Guest})
			i = len(s.list) - 1
		}
		r := s.list[i]
		r.Points += x.Points
		r.Matches++
		r.Last = now
		if x.Won {
			r.Wins++
		}
		if x.Game != "" {
			if r.Games == nil {
				r.Games = map[string]*GameStat{}
			}
			g := r.Games[x.Game]
			if g == nil {
				g = &GameStat{}
				r.Games[x.Game] = g
			}
			g.Points += x.Points
			g.Matches++
			if x.Won {
				g.Wins++
			}
		}
	}
	for len(s.list) > maxRanked {
		old := -1
		for i, r := range s.list {
			if r.Guest && (old < 0 || r.Last.Before(s.list[old].Last)) {
				old = i
			}
		}
		if old < 0 {
			break
		}
		s.list = slices.Delete(s.list, old, old+1)
	}
	if s.path == "" {
		return
	}
	b, _ := json.MarshalIndent(scoresFile{s.list}, "", " ")
	_ = disk.Write(s.path, b)
}

// Top devolve os n primeiros: vitorias, depois pontos.
func (s *Scores) Top(n int) []Rank {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Rank, 0, len(s.list))
	for _, r := range s.list {
		c := *r
		c.Games = make(map[string]*GameStat, len(r.Games))
		for k, g := range r.Games {
			v := *g
			c.Games[k] = &v
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Rank) int {
		return cmp.Or(cmp.Compare(b.Wins, a.Wins), cmp.Compare(b.Points, a.Points), strings.Compare(a.Name, b.Name))
	})
	return out[:min(n, len(out))]
}
