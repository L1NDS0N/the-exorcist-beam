package adbwifi

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"path/filepath"
	"testing"
)

// Receptor falso no protocolo do MirrorService do APK.
func TestReceptorBeam(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	got := make(chan []byte, 1)
	go func() {
		c, _ := ln.Accept()
		r := bufio.NewReader(c)
		if l, _ := r.ReadString('\n'); l != "BEAM1 chave-de-teste-123456\n" {
			c.Close()
			return
		}
		io.WriteString(c, "OK\n")
		h := make([]byte, 14)
		io.ReadFull(r, h)
		d := make([]byte, binary.BigEndian.Uint32(h[2:]))
		io.ReadFull(r, d)
		got <- append(h[:1:1], d...)
	}()
	c, err := dialReceiver(context.Background(), ln.Addr().String(), "chave-de-teste-123456")
	if err != nil {
		t.Fatal(err)
	}
	writeBeam(c, Packet{Type: 1, Data: []byte("SPS")})
	if g := <-got; string(g) != "\x01SPS" {
		t.Fatalf("%q", g)
	}
}

func TestManagerSemPareamento(t *testing.T) {
	d := t.TempDir()
	m := &Manager{KeyPath: filepath.Join(d, "k"), PhonePath: filepath.Join(d, "p.json")}
	if err := m.StartMirror(MirrorOpts{}); err == nil {
		t.Fatal("espelhou sem celular pareado")
	}
	if s := m.Status(); s.Paired || s.State != "ocioso" {
		t.Fatal(s)
	}
}
