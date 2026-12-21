package auth

import (
	"testing"
	"time"
)

func TestFotoSoDoGoogle(t *testing.T) {
	s, _ := New("", time.Now)
	n, _ := s.AddGoogle("1", "ana@example.com", "Ana")
	ok := "https://lh3.googleusercontent.com/a/x=s96-c"
	if s.SetPicture(n, ok) != nil || s.Picture(n) != ok {
		t.Fatalf("got %q", s.Picture(n))
	}
	for _, bad := range []string{"http://lh3.googleusercontent.com/a", "https://malicioso.example/a.png", "javascript:alert(1)", "https://xgoogleusercontent.com/a"} {
		s.SetPicture(n, bad)
		if s.Picture(n) != "" {
			t.Fatalf("aceitou %q", bad)
		}
	}
}
