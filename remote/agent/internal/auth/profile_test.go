package auth

import (
	"testing"
	"time"
)

func TestPerfilEGoogle(t *testing.T) {
	s, _ := New("", time.Now)
	s.AddUser("ana", "123456", Admin, true)
	g, _ := s.AddGoogle("sub-bia", "bia@x.com", "Bia")
	if err := s.SetProfile("ana", "Ana", "https://media.tenor.com/a.gif"); err != nil {
		t.Fatal(err)
	}
	if u, _ := s.Me("ana"); u.Display != "Ana" || u.Picture != "https://media.tenor.com/a.gif" || !u.Password || u.Google {
		t.Fatalf("%+v", u)
	}
	if s.SetProfile("ana", "x\u0007", "") != ErrBadDisplay {
		t.Fatal("controle aceito")
	}
	if s.LinkGoogle("ana", "sub-bia", "bia@x.com") != ErrGoogleTaken {
		t.Fatal("conta Google de outro aceita")
	}
	if s.UnlinkGoogle(g) != ErrNeedPassword {
		t.Fatal("conta so-Google ficaria sem acesso")
	}
	// foto do perfil vence a do Google
	s.SetPicture("ana", "https://lh3.googleusercontent.com/a")
	if s.Picture("ana") != "https://media.tenor.com/a.gif" {
		t.Fatal(s.Picture("ana"))
	}
}
