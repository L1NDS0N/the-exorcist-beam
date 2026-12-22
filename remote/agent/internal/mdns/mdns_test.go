package mdns

import (
	"net"
	"testing"

	"github.com/miekg/dns"
)

func info() *Info {
	return &Info{Name: "Projetor HY300", Host: "hy300", Port: 8443,
		TXT: map[string]string{"version": "1.2", "https": "1", "sha256": "ab12"},
		IPs: func() []net.IP { return []net.IP{net.IPv4(192, 168, 1, 50)} }}
}

func TestPTRQueryGivesFullService(t *testing.T) {
	q := new(dns.Msg)
	q.SetQuestion(Service, dns.TypePTR)
	r := info().Answer(q)
	if r == nil || len(r.Answer) != 1 {
		t.Fatalf("resposta: %v", r)
	}
	if p := r.Answer[0].(*dns.PTR).Ptr; p != `Projetor HY300._exorcistbeam._tcp.local.` {
		t.Fatalf("ptr %q", p)
	}
	var port uint16
	var txt []string
	var ip net.IP
	for _, x := range r.Extra {
		switch v := x.(type) {
		case *dns.SRV:
			port = v.Port
		case *dns.TXT:
			txt = v.Txt
		case *dns.A:
			ip = v.A
		}
	}
	if port != 8443 || ip.String() != "192.168.1.50" {
		t.Fatalf("porta %d ip %v", port, ip)
	}
	want := []string{"version=1.2", "https=1", "sha256=ab12"}
	for i := range want {
		if txt[i] != want[i] {
			t.Fatalf("txt %v", txt)
		}
	}
	if _, err := r.Pack(); err != nil {
		t.Fatal(err)
	}
}

func TestIgnoresOtherServicesAndResponses(t *testing.T) {
	q := new(dns.Msg)
	q.SetQuestion("_googlecast._tcp.local.", dns.TypePTR)
	if info().Answer(q) != nil {
		t.Fatal("respondeu servico alheio")
	}
	q.SetQuestion(Service, dns.TypePTR)
	q.Response = true
	if info().Answer(q) != nil {
		t.Fatal("respondeu a uma resposta")
	}
}

func TestKnownAnswerSuppression(t *testing.T) {
	s := info()
	q := new(dns.Msg)
	q.SetQuestion(Service, dns.TypePTR)
	ptr, _, _, _ := s.records()
	q.Answer = []dns.RR{ptr}
	if s.Answer(q) != nil {
		t.Fatal("deveria calar: cliente ja conhece")
	}
}

func TestMetaQueryAndHost(t *testing.T) {
	q := new(dns.Msg)
	q.SetQuestion(meta, dns.TypePTR)
	if r := info().Answer(q); r == nil || r.Answer[0].(*dns.PTR).Ptr != Service {
		t.Fatalf("meta: %v", r)
	}
	q.SetQuestion("HY300.local.", dns.TypeA)
	if r := info().Answer(q); r == nil || len(r.Answer) != 1 {
		t.Fatalf("host: %v", r)
	}
}
