package sounds

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestParseAmostra(t *testing.T) {
	b, err := os.ReadFile("testdata/search.html")
	if err != nil {
		t.Fatal(err)
	}
	got := Parse(string(b))
	if len(got) != 4 {
		t.Fatalf("esperava 4 sons, veio %d: %+v", len(got), got)
	}
	if got[0].Title != "BRUH" || got[0].URL != "https://www.myinstants.com/media/sounds/movie_1.mp3" {
		t.Fatalf("primeiro: %+v", got[0])
	}
	if got[3].Title != "Tom & Jerry" || got[3].URL != "https://www.myinstants.com/media/sounds/x&y.mp3" {
		t.Fatalf("entidades: %+v", got[3])
	}
	for _, s := range got {
		if !Valid(s.URL) {
			t.Fatalf("invalido: %s", s.URL)
		}
	}
}

func TestValid(t *testing.T) {
	for u, want := range map[string]bool{
		"https://www.myinstants.com/media/sounds/a.mp3":      true,
		"http://www.myinstants.com/media/sounds/a.mp3":       false,
		"https://evil.example/media/sounds/a.mp3":            false,
		"https://www.myinstants.com/media/sounds/../x.mp3":   false,
		"https://www.myinstants.com/media/images/a.mp3":      false,
		"https://www.myinstants.com/media/sounds/a.mp3.html": false,
	} {
		if Valid(u) != want {
			t.Errorf("%s: want %v", u, want)
		}
	}
}

func TestSearchCacheELimite(t *testing.T) {
	page, _ := os.ReadFile("testdata/search.html")
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Write(page)
	}))
	defer srv.Close()
	now := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	f := New()
	f.Base, f.Now = srv.URL, func() time.Time { return now }
	ctx := context.Background()
	for range 3 {
		if hits, err := f.Search(ctx, "  Bruh "); err != nil || len(hits) != 4 {
			t.Fatal(hits, err)
		}
	}
	if calls != 1 {
		t.Fatalf("cache: %d idas ao site", calls)
	}
	for i := range 9 {
		f.Search(ctx, string(rune('a'+i)))
	}
	if _, err := f.Search(ctx, "zzz"); err != ErrBusy {
		t.Fatalf("deveria limitar: %v", err)
	}
	now = now.Add(time.Minute)
	if _, err := f.Search(ctx, "zzz"); err != nil {
		t.Fatal(err)
	}
}
