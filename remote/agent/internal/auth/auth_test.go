package auth

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	if _, err := s.ClaimPairing(p.Secret, "", "ana", "segredo1", "x"); err != ErrLogin {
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
	s.AddUser("ana", "segredo1", Admin, false)
	p := s.StartPairing()
	adv(PairTTL + time.Second)
	if _, err := s.ClaimPairing("", p.Code, "ana", "segredo1", ""); err != ErrLogin {
		t.Fatal("codigo expirado aceito")
	}
	p = s.StartPairing()
	wrong := "000000"
	if p.Code == wrong {
		wrong = "111111"
	}
	for i := 0; i < maxCodeTry; i++ {
		s.ClaimPairing("", wrong, "ana", "segredo1", "")
	}
	if _, err := s.ClaimPairing("", p.Code, "ana", "segredo1", ""); err != ErrLogin {
		t.Fatal("deveria bloquear apos tentativas erradas")
	}
}

// O QR e 2o fator: sozinho nunca entra, e nenhum erro revela se a conta existe.
func TestQRSozinhoNaoEntraENaoRevelaConta(t *testing.T) {
	now, _ := clock()
	s, _ := New("", now)
	s.AddUser("ana", "segredo1", Admin, false)
	s.AddUser("bia", "segredo2", User, true)
	for _, c := range [][2]string{{"bia", ""}, {"ana", ""}, {"bia", "errada"}, {"ninguem", "segredo2"}, {"ninguem", ""}} {
		p := s.StartPairing()
		if _, err := s.ClaimPairing(p.Secret, "", c[0], c[1], ""); err != ErrLogin {
			t.Fatalf("%v: %v", c, err)
		}
		if !s.PairingActive() {
			t.Fatalf("%v: senha errada gastou o QR", c)
		}
	}
	p := s.StartPairing()
	if _, err := s.ClaimPairing(p.Secret, "", "bia", "segredo2", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ClaimPairing("", "", "bia", "segredo2", ""); err != ErrLogin {
		t.Fatal("senha sem QR abriu sessao pelo ClaimPairing")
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

func TestContaGoogleSemSenha(t *testing.T) {
	s, _ := New(filepath.Join(t.TempDir(), "u.json"), time.Now)
	n, err := s.AddGoogle("sub1", "Ana.Silva+x@gmail.com", "Ana")
	if err != nil || n != "ana.silvax" {
		t.Fatal(n, err)
	}
	if u := s.Users(); u[0].Role != Admin || u[0].Email != "Ana.Silva+x@gmail.com" {
		t.Fatal("primeiro usuario deveria ser admin", u)
	}
	if _, err := s.Login(n, "", ""); err == nil {
		t.Fatal("conta Google nao deveria entrar com senha vazia")
	}
	n2, _ := s.AddGoogle("sub2", "ana.silvax@outro.com", "Ana 2")
	if n2 != "ana.silvax2" {
		t.Fatal(n2)
	}
	if got, ok := s.GoogleUser("sub2"); !ok || got != n2 {
		t.Fatal("ligacao")
	}
	s.BlockGoogle("sub3", "mal@x.com")
	s2, _ := New(s.path, time.Now)
	if !s2.GoogleBlocked("sub3") || s2.GoogleBlocked("sub1") {
		t.Fatal("bloqueio nao persistiu")
	}
	if tok, err := s2.SessionFor(n, "ua"); err != nil || tok == "" {
		t.Fatal(err)
	}
}

func TestAdminPrecisaSenhaEQR(t *testing.T) {
	now, _ := clock()
	s, _ := New("", now)
	s.AddUser("root", "segredo1", Admin, true)
	p := s.StartPairing()
	if _, err := s.ClaimPairing(p.Secret, "", "root", "", ""); err != ErrLogin {
		t.Fatalf("admin entrou sem senha: %v", err)
	}
	if _, err := s.ClaimPairing("", "", "root", "segredo1", ""); err != ErrLogin {
		t.Fatalf("admin entrou sem QR: %v", err)
	}
	tok, err := s.ClaimPairing(p.Secret, "", "root", "segredo1", "")
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := s.Check(tok); u.Role != Admin {
		t.Fatal("sessao errada")
	}
}

func TestAparelhoLembraVariasContas(t *testing.T) {
	now, adv := clock()
	s, _ := New("", now)
	s.AddUser("root", "segredo1", Admin, false)
	s.AddUser("bia", "segredo2", User, false)
	s.AddUser("caio", "segredo3", User, false)
	dt, err := s.RememberDevice("", "root", "celular")
	if err != nil {
		t.Fatal(err)
	}
	if dt2, _ := s.RememberDevice(dt, "bia", "celular"); dt2 != dt {
		t.Fatal("deveria reaproveitar o aparelho")
	}
	us := s.DeviceUsers(dt)
	if len(us) != 2 || us[0].Name != "bia" || us[1].Name != "root" || us[0].Role != "" {
		t.Fatalf("lista: %+v", us)
	}
	if s.DeviceHas(dt, "caio") || !s.DeviceHas(dt, "root") || s.DeviceHas("outro", "root") {
		t.Fatal("DeviceHas")
	}
	if len(s.DeviceUsers("outro")) != 0 {
		t.Fatal("outro aparelho viu contas")
	}
	s.ForgetOnDevice(dt, "bia")
	if s.DeviceHas(dt, "bia") {
		t.Fatal("esquecer nao valeu")
	}
	if ds := s.Devices("root"); len(ds) != 1 || ds[0].Agent != "celular" {
		t.Fatalf("aparelhos: %v", ds)
	}
	adv(DeviceTTL + time.Hour)
	if s.DeviceHas(dt, "root") {
		t.Fatal("vencido ainda vale")
	}
	s.RememberDevice(dt, "root", "pc")
	if err := s.RevokeDevice("root", s.Devices("root")[0].ID); err != nil {
		t.Fatal(err)
	}
	if s.DeviceHas(dt, "root") {
		t.Fatal("revogado ainda vale")
	}
}

func TestMigracaoTiraQRSemSenha(t *testing.T) {
	now, _ := clock()
	f := filepath.Join(t.TempDir(), "users.json")
	os.WriteFile(f, []byte(`{"users":[{"name":"root","role":"admin","qr":true},{"name":"bia","role":"user","qr":true}]}`), 0o600)
	s, err := New(f, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range s.Users() {
		if u.QR {
			t.Fatalf("migracao: %+v", u)
		}
	}
	if b, _ := os.ReadFile(f); strings.Contains(string(b), `"qr": true`) {
		t.Fatalf("nao gravou: %s", b)
	}
}

func TestVerifyJuntoComTrocaDeSenha(t *testing.T) {
	s, _ := New("", time.Now)
	if err := s.AddUser("ana", "segredo1", Admin, true); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() { // mesma senha, sal novo a cada vez
		defer close(stop)
		for range 20 {
			if err := s.SetPassword("ana", "segredo1", ""); err != nil {
				t.Error(err)
			}
		}
	})
	for range 4 {
		wg.Go(func() {
			for {
				if !s.Verify("ana", "segredo1") {
					t.Error("senha certa recusada durante a troca")
					return
				}
				select {
				case <-stop:
					return
				default:
				}
			}
		})
	}
	wg.Wait()
	if s.Verify("ana", "outra") {
		t.Fatal("senha errada aceita")
	}
}
