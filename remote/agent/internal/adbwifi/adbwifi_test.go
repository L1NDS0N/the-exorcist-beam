package adbwifi

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPubKeyIgualAoAdb(t *testing.T) {
	home, _ := os.UserHomeDir()
	priv := filepath.Join(home, ".android", "adbkey")
	pub, err := os.ReadFile(priv + ".pub")
	if err != nil {
		t.Skip("sem ~/.android/adbkey")
	}
	k, err := LoadOrCreateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	line, _ := PubKeyLine(&k.PublicKey, "x")
	want := strings.Fields(string(pub))[0]
	if got := strings.Fields(string(line))[0]; got != want {
		t.Fatalf("pubkey difere do adb oficial")
	}
}

func TestQR(t *testing.T) {
	if got := PairingQR("studio-a;b", "123"); got != `WIFI:T:ADB;S:studio-a\;b;P:123;;` {
		t.Fatal(got)
	}
	s, p := NewPairing()
	if !strings.HasPrefix(s, "studio-") || len(p) != 12 {
		t.Fatal(s, p)
	}
}

// adbd falso: AUTH por assinatura, depois um shell que ecoa o comando.
func TestHandshakeEShell(t *testing.T) {
	k, err := LoadOrCreateKey(filepath.Join(t.TempDir(), "k"))
	if err != nil {
		t.Fatal(err)
	}
	cli, srv := net.Pipe()
	go func() {
		m, _ := readMsg(srv)
		if m.cmd != cmdCNXN {
			return
		}
		tok := bytes.Repeat([]byte{7}, 20)
		writeMsg(srv, msg{cmdAUTH, authToken, 0, tok})
		m, _ = readMsg(srv)
		if rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA1, tok, m.data) != nil {
			return
		}
		writeMsg(srv, msg{cmdCNXN, version, maxData, []byte("device::ro.product.model=fake\x00")})
		m, _ = readMsg(srv)
		svc := strings.TrimSuffix(string(m.data), "\x00")
		writeMsg(srv, msg{cmdOKAY, 99, m.a0, nil})
		writeMsg(srv, msg{cmdWRTE, 99, m.a0, []byte("eco " + svc)})
		readMsg(srv) // OKAY
		writeMsg(srv, msg{cmdCLSE, 99, m.a0, nil})
		io.Copy(io.Discard, srv)
	}()
	c, err := Handshake(cli, k, "t")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.Banner, "fake") {
		t.Fatal(c.Banner)
	}
	out, err := c.Shell("getprop")
	if err != nil || out != "eco shell:getprop" {
		t.Fatalf("%q %v", out, err)
	}
}

// ADBWIFI_ADDR=ip:porta testa contra um adbd real com ~/.android/adbkey (so leitura).
func TestAparelhoReal(t *testing.T) {
	addr := os.Getenv("ADBWIFI_ADDR")
	if addr == "" {
		t.Skip("defina ADBWIFI_ADDR")
	}
	home, _ := os.UserHomeDir()
	k, err := LoadOrCreateKey(filepath.Join(home, ".android", "adbkey"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := Dial(addr, k, "adbwifi-test")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	out, err := c.Shell("getprop ro.product.model")
	t.Logf("banner=%.60q modelo=%q err=%v", c.Banner, out, err)
	if err != nil || strings.TrimSpace(out) == "" {
		t.Fatal("sem resposta")
	}
}
