package api

import (
	"net"
	"strings"
	"testing"
)

func TestAccess(t *testing.T) {
	s := &Server{Addr: ":8300", TLS: true}
	a, err := s.access([]net.IP{net.IPv4(192, 168, 0, 9)})
	if err != nil {
		t.Fatal(err)
	}
	if a.Link != "https://192.168.0.9:8300" || a.Host != "192.168.0.9" || a.Port != "8300" || a.Alt != "" {
		t.Fatalf("endereco errado: %+v", a)
	}
	rows := strings.Split(a.QR, ",")
	if len(rows) < 21 || len(rows[0]) != len(rows) {
		t.Fatalf("QR deveria ser quadrado: %d linhas", len(rows))
	}
	s = &Server{Addr: "0.0.0.0:9000"}
	if a, _ := s.access(nil); a.Link != "http://127.0.0.1:9000" {
		t.Fatalf("sem rede/sem TLS: %+v", a)
	}
}
