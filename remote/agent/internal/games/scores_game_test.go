package games

import (
	"testing"
	"time"
)

func TestScoresPerGame(t *testing.T) {
	s := loadScores("")
	now := time.Now()
	s.Add(now, []Result{{Game: "quiz", Name: "ana", Points: 5, Won: true}, {Game: "quiz", Name: "bia", Points: 2}})
	s.Add(now, []Result{{Game: "bingo", Name: "ana", Points: 1}, {Game: "bingo", Name: "bia", Points: 10, Won: true}})
	s.Add(now, []Result{{Game: "quiz", Name: "ana", Points: 3, Won: true}, {Name: "ana", Points: 100}})
	var ana Rank
	for _, r := range s.Top(5) {
		if r.Name == "ana" {
			ana = r
		}
	}
	if ana.Points != 109 || ana.Wins != 2 || ana.Matches != 4 {
		t.Fatalf("total: %+v", ana)
	}
	if q := ana.Games["quiz"]; q == nil || q.Points != 8 || q.Wins != 2 || q.Matches != 2 {
		t.Fatalf("quiz: %+v", q)
	}
	if b := ana.Games["bingo"]; b == nil || b.Points != 1 || b.Wins != 0 {
		t.Fatalf("bingo: %+v", b)
	}
	if len(ana.Games) != 2 {
		t.Fatalf("partida sem jogo fica so no total: %v", ana.Games)
	}
	ana.Games["quiz"].Points = 0
	for _, r := range s.Top(5) {
		if r.Name == "ana" && r.Games["quiz"].Points != 8 {
			t.Fatal("Top deve devolver copia")
		}
	}
}
