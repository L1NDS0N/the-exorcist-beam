package adbwifi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"net"
	"testing"

	"filippo.io/edwards25519"
)

// Testes portados de BoringSSL crypto/curve25519/spake25519_test.cc.

type spakeRun struct {
	alicePw, bobPw         string
	aliceNames, bobNames   [2]string
	aliceNoHack, bobNoHack bool
	corrupt                int // -1 = nao corrompe
}

func (r spakeRun) run(t *testing.T) bool {
	var ra, rb [64]byte
	rand.Read(ra[:])
	rand.Read(rb[:])
	a, err := newSpake2Opt(spakeAlice, []byte(r.aliceNames[0]), []byte(r.aliceNames[1]), []byte(r.alicePw), ra, r.aliceNoHack)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newSpake2Opt(spakeBob, []byte(r.bobNames[0]), []byte(r.bobNames[1]), []byte(r.bobPw), rb, r.bobNoHack)
	am := append([]byte(nil), a.myMsg...)
	if r.corrupt >= 0 {
		am[r.corrupt/8] ^= 1 << (r.corrupt % 8)
	}
	kb, err1 := b.process(am)
	ka, err2 := a.process(b.myMsg)
	if err1 != nil || err2 != nil {
		return false
	}
	return bytes.Equal(ka, kb)
}

func base() spakeRun {
	return spakeRun{alicePw: "password", bobPw: "password",
		aliceNames: [2]string{"alice", "bob"}, bobNames: [2]string{"bob", "alice"}, corrupt: -1}
}

func TestSpake2(t *testing.T) {
	for i := 0; i < 20; i++ {
		if !base().run(t) {
			t.Fatal("chaves diferem")
		}
	}
}

func TestSpake2OldAliceOldBob(t *testing.T) {
	for i := 0; i < 20; i++ {
		r := base()
		r.aliceNoHack = true
		if !r.run(t) {
			t.Fatal("old alice")
		}
		r = base()
		r.bobNoHack = true
		if !r.run(t) {
			t.Fatal("old bob")
		}
	}
}

func TestSpake2WrongPasswordNamesCorrupt(t *testing.T) {
	r := base()
	r.bobPw = "wrong password"
	if r.run(t) {
		t.Fatal("senha errada combinou")
	}
	r = base()
	r.bobNames = [2]string{"charlie", "alice"}
	if r.run(t) {
		t.Fatal("nomes errados combinaram")
	}
	for i := 0; i < 8*32; i++ {
		r = base()
		r.corrupt = i
		if r.run(t) {
			t.Fatalf("mensagem corrompida no bit %d combinou", i)
		}
	}
}

// Confere M e N contra o genpoint() do comentario do BoringSSL.
func TestSpake2Pontos(t *testing.T) {
	for _, c := range []struct {
		seed string
		p    *edwards25519.Point
	}{{"edwards25519 point generation seed (N)", spakeN}, {"edwards25519 point generation seed (M)", spakeM}} {
		v := sha256.Sum256([]byte(c.seed))
		for {
			if p, err := new(edwards25519.Point).SetBytes(v[:]); err == nil {
				if p.Equal(c.p) != 1 {
					t.Fatalf("%s difere da tabela", c.seed)
				}
				break
			}
			v = sha256.Sum256(v[:])
		}
	}
}

// adbd falso de pareamento (papel Bob), seguindo pairing_connection.cpp.
func fakePairServer(t *testing.T, nc net.Conn, password string) (gotInfo []byte, err error) {
	k, _ := LoadOrCreateKey(t.TempDir() + "/srv")
	cert, _ := ClientCert(k)
	tc := tls.Server(nc, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, ClientAuth: tls.RequireAnyClientCert})
	if err := tc.Handshake(); err != nil {
		return nil, err
	}
	st := tc.ConnectionState()
	ekm, _ := st.ExportKeyingMaterial("adb-label\x00", nil, 64)
	sp, _ := randomSpake2(spakeBob, pairServerName, pairClientName, append([]byte(password), ekm...))
	their, err := readPairPacket(tc, pairSpake2Msg)
	if err != nil {
		return nil, err
	}
	writePairPacket(tc, pairSpake2Msg, sp.myMsg)
	km, _ := sp.process(their)
	c, _ := newPairCipher(km)
	enc, err := readPairPacket(tc, pairPeerInfo)
	if err != nil {
		return nil, err
	}
	info, err := c.open(enc)
	if err != nil {
		tc.Close()
		return nil, err
	}
	mine := make([]byte, peerInfoSize)
	mine[0] = 1
	copy(mine[1:], "adb-GUID-fake")
	writePairPacket(tc, pairPeerInfo, c.seal(mine))
	return info, nil
}

func TestPair(t *testing.T) {
	k, _ := LoadOrCreateKey(t.TempDir() + "/k")
	for _, pw := range []string{"123456", "errada"} {
		cli, srv := net.Pipe()
		done := make(chan []byte, 1)
		go func() { info, _ := fakePairServer(t, srv, "123456"); srv.Close(); done <- info }()
		peer, err := pairOn(cli, pw, k, "hy300")
		info := <-done
		if pw == "123456" {
			if err != nil || !bytes.HasPrefix(peer[1:], []byte("adb-GUID-fake")) || info[0] != 0 {
				t.Fatalf("pareamento falhou: %v", err)
			}
			line, _ := PubKeyLine(&k.PublicKey, "hy300")
			if !bytes.HasPrefix(info[1:], line) {
				t.Fatal("PeerInfo sem a chave")
			}
		} else if err == nil {
			t.Fatal("senha errada pareou")
		}
	}
}
