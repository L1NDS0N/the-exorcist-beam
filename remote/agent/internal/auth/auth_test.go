package auth

import (
	"path/filepath"
	"testing"
	"time"
)

func clock() (func() time.Time, func(time.Duration)) {
	t := time.Date(2026, 12, 21, 20, 0, 0, 0, time.UTC)
	return func() time.Time { return t }, func(d time.Duration) { t = t.Add(d) }
}

func TestSetupPorQRCriaAdmin(t *testing.T) {
	now, _ := clock()
	s, _ := New("", now)
	if !s.NeedsSetup() {
		t.Fatal("deveria precisar de setup")
	}
	p := s.StartPairing()
	if _, err := s.ClaimPairing(p.Secret, "", "ana", "123", "x"); err != ErrWeakPass {
		t.Fatalf("senha fraca aceita: %v", err)
	}
	tok, err := s.ClaimPairing(p.Secret, "", "ana", "segredo1", "x")
	if err != nil {
		t.Fatal(err)
	}
	u, ok := s.Check(tok)
	if !ok || u.Role != Admin {
		t.Fatalf("sessao: %v %v", u, ok)
	}
	if _, err := s.ClaimPairing(p.Secret, "", "ana", "", "x"); err != ErrPairing {
		t.Fatal("QR deveria ser de uso unico")
	}
}

func TestLoginSenha(t *testing.T) {
	now, _ := clock()
	s, _ := New("", now)
	s.AddUser("ana", "segredo1", Admin, true)
	if _, err := s.Login("ana", "errada", ""); err != ErrBadLogin {
		t.Fatal("senha errada aceita")
	}
	if _, err := s.Login("ninguem", "segredo1", ""); err != ErrBadLogin {
		t.Fatal("usuario inexistente aceito")
	}
	tok, err := s.Login("ana", "segredo1", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Logout(tok)
	if _, ok := s.Check(tok); ok {
		t.Fatal("logout nao encerrou")
	}
}

func TestCodigoExpiraEBloqueia(t *testing.T) {
	now, adv := clock()
	s, _ := New("", now)
	s.AddUser("ana", "segredo1", Admin, true)
	p := s.StartPairing()
	adv(PairTTL + time.Second)
	if _, err := s.ClaimPairing("", p.Code, "ana", "", ""); err != ErrPairing {
		t.Fatal("codigo expirado aceito")
	}
	p = s.StartPairing()
	wrong := "000000"
	if p.Code == wrong {
		wrong = "111111"
	}
	for i := 0; i < maxCodeTry; i++ {
		s.ClaimPairing("", wrong, "ana", "", "")
	}
	if _, err := s.ClaimPairing("", p.Code, "ana", "", ""); err != ErrPairing {
		t.Fatal("deveria bloquear apos tentativas erradas")
	}
}

func TestQRRespeitaPermissao(t *testing.T) {
	now, _ := clock()
	s, _ := New("", now)
	s.AddUser("ana", "segredo1", Admin, false)
	s.AddUser("bia", "segredo2", User, true)
	p := s.StartPairing()
	us, setup, err := s.PairUsers(p.Secret, "")
	if err != nil || setup || len(us) != 1 || us[0].Name != "bia" {
		t.Fatalf("lista: %v %v %v", us, setup, err)
	}
	if _, err := s.ClaimPairing(p.Secret, "", "ana", "", ""); err != ErrPairing {
		t.Fatal("ana nao permite QR")
	}
	if _, err := s.ClaimPairing(p.Secret, "", "bia", "", ""); err != nil {
		t.Fatal(err)
	}
}

func TestUltimoAdminEPersistencia(t *testing.T) {
	now, _ := clock()
	f := filepath.Join(t.TempDir(), "users.json")
	s, _ := New(f, now)
	s.AddUser("ana", "segredo1", Admin, true)
	if err := s.DeleteUser("ana"); err != ErrLastAdmin {
		t.Fatal("removeu ultimo admin")
	}
	if err := s.Update("ana", User, true); err != ErrLastAdmin {
		t.Fatal("rebaixou ultimo admin")
	}
	tok, _ := s.Login("ana", "segredo1", "")
	s2, err := New(f, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s2.Check(tok); !ok {
		t.Fatal("sessao nao persistiu")
	}
	s2.SetPassword("ana", "novasenha", "")
	if _, ok := s2.Check(tok); ok {
		t.Fatal("trocar senha deveria derrubar sessoes")
	}
	if err := s2.AddUser("a b", "segredo1", User, true); err != ErrBadName {
		t.Fatal("nome invalido aceito")
	}
}
