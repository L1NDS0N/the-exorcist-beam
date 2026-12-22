// Package mdns anuncia o painel na rede local por mDNS/DNS-SD (_exorcistbeam._tcp), para o app do
// celular achar o projetor sozinho (issue #4). Responde so a consultas e faz um anuncio curto ao
// iniciar; nao gera trafego periodico.
package mdns

import (
	"context"
	"log"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/ipv4"
)

// Service e o tipo anunciado.
const Service = "_exorcistbeam._tcp.local."

const meta = "_services._dns-sd._udp.local."

var group = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// Info descreve o projetor anunciado.
type Info struct {
	Name    string            // nome visivel (instancia), ex.: "Projetor HY300"
	Host    string            // rotulo do host, ex.: "hy300" (vira hy300.local.)
	Port    int               // porta real do painel
	TXT     map[string]string // versao, https, sha256...
	IPs     func() []net.IP   // IPv4 atuais (padrao: interfaces locais)
	Logf    func(string, ...any)
	TTL     uint32
	conn    *ipv4.PacketConn
	rawConn net.PacketConn
}

func (s *Info) instance() string { return escape(s.Name) + "." + Service }
func (s *Info) host() string     { return s.Host + ".local." }

func escape(l string) string {
	r := strings.NewReplacer(`\`, `\\`, `.`, `\.`)
	return r.Replace(l)
}

func (s *Info) ttl() uint32 {
	if s.TTL == 0 {
		return 120
	}
	return s.TTL
}

func (s *Info) ips() []net.IP {
	if s.IPs != nil {
		return s.IPs()
	}
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			out = append(out, n.IP.To4())
		}
	}
	return out
}

func (s *Info) records() (ptr, srv, txt dns.RR, a []dns.RR) {
	t := s.ttl()
	ptr = &dns.PTR{Hdr: dns.RR_Header{Name: Service, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: t}, Ptr: s.instance()}
	srv = &dns.SRV{Hdr: dns.RR_Header{Name: s.instance(), Rrtype: dns.TypeSRV, Class: dns.ClassINET | 1<<15, Ttl: t}, Port: uint16(s.Port), Target: s.host()}
	var kv []string
	for _, k := range []string{"version", "https", "sha256", "path"} {
		if v, ok := s.TXT[k]; ok {
			kv = append(kv, k+"="+v)
		}
	}
	for k, v := range s.TXT {
		switch k {
		case "version", "https", "sha256", "path":
		default:
			kv = append(kv, k+"="+v)
		}
	}
	if len(kv) == 0 {
		kv = []string{""}
	}
	txt = &dns.TXT{Hdr: dns.RR_Header{Name: s.instance(), Rrtype: dns.TypeTXT, Class: dns.ClassINET | 1<<15, Ttl: t}, Txt: kv}
	for _, ip := range s.ips() {
		a = append(a, &dns.A{Hdr: dns.RR_Header{Name: s.host(), Rrtype: dns.TypeA, Class: dns.ClassINET | 1<<15, Ttl: t}, A: ip})
	}
	return
}

// Answer monta a resposta para uma consulta; nil quando nada nos diz respeito.
func (s *Info) Answer(q *dns.Msg) *dns.Msg {
	if q.Response || q.Opcode != dns.OpcodeQuery {
		return nil
	}
	ptr, srv, txt, a := s.records()
	r := new(dns.Msg)
	r.Response, r.Authoritative = true, true
	add := func(sec *[]dns.RR, rr ...dns.RR) {
		for _, x := range rr {
			dup := false
			for _, y := range append(append([]dns.RR{}, r.Answer...), r.Extra...) {
				if dns.IsDuplicate(x, y) {
					dup = true
				}
			}
			if !dup {
				*sec = append(*sec, x)
			}
		}
	}
	for _, qq := range q.Question {
		name := strings.ToLower(qq.Name)
		any := qq.Qtype == dns.TypeANY
		switch {
		case name == meta && (qq.Qtype == dns.TypePTR || any):
			add(&r.Answer, &dns.PTR{Hdr: dns.RR_Header{Name: meta, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: s.ttl()}, Ptr: Service})
		case name == Service && (qq.Qtype == dns.TypePTR || any):
			add(&r.Answer, ptr)
			add(&r.Extra, srv, txt)
			add(&r.Extra, a...)
		case name == strings.ToLower(s.instance()):
			if qq.Qtype == dns.TypeSRV || any {
				add(&r.Answer, srv)
				add(&r.Extra, a...)
			}
			if qq.Qtype == dns.TypeTXT || any {
				add(&r.Answer, txt)
			}
		case name == strings.ToLower(s.host()) && (qq.Qtype == dns.TypeA || any):
			add(&r.Answer, a...)
		}
	}
	// conhecidas pelo cliente (known-answer suppression) nao precisam ir de novo
	if len(q.Answer) > 0 {
		var keep []dns.RR
		for _, x := range r.Answer {
			known := false
			for _, k := range q.Answer {
				if dns.IsDuplicate(x, k) && k.Header().Ttl > x.Header().Ttl/2 {
					known = true
				}
			}
			if !known {
				keep = append(keep, x)
			}
		}
		r.Answer = keep
	}
	if len(r.Answer) == 0 {
		return nil
	}
	return r
}

func (s *Info) logf(f string, a ...any) {
	if s.Logf != nil {
		s.Logf(f, a...)
	} else {
		log.Printf(f, a...)
	}
}

// Run escuta na porta 5353 (todas as interfaces com multicast) ate ctx acabar.
func (s *Info) Run(ctx context.Context) error {
	lc := net.ListenConfig{Control: reuse}
	c, err := lc.ListenPacket(ctx, "udp4", "0.0.0.0:5353")
	if err != nil {
		return err
	}
	defer c.Close()
	p := ipv4.NewPacketConn(c)
	_ = p.SetControlMessage(ipv4.FlagInterface, true)
	ifs, _ := net.Interfaces()
	joined := 0
	for i := range ifs {
		f := ifs[i]
		if f.Flags&net.FlagUp == 0 || f.Flags&net.FlagMulticast == 0 || f.Flags&net.FlagLoopback != 0 {
			continue
		}
		if p.JoinGroup(&f, group) == nil {
			joined++
		}
	}
	if joined == 0 { // Android as vezes nao lista flags; tenta a interface padrao
		if err := p.JoinGroup(nil, group); err != nil {
			return err
		}
	}
	_ = p.SetMulticastTTL(255)
	s.conn, s.rawConn = p, c
	go func() { <-ctx.Done(); c.Close() }()
	s.announce()
	s.logf("mDNS: anunciando %q em %s porta %d", s.Name, Service, s.Port)
	buf := make([]byte, 9000)
	for {
		n, _, from, err := p.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		q := new(dns.Msg)
		if q.Unpack(buf[:n]) != nil {
			continue
		}
		r := s.Answer(q)
		if r == nil {
			continue
		}
		b, err := r.Pack()
		if err != nil {
			continue
		}
		ua, _ := from.(*net.UDPAddr)
		unicast := ua != nil && ua.Port != 5353 // consulta "legada": responde direto
		for _, qq := range q.Question {
			if qq.Qclass&(1<<15) != 0 {
				unicast = true
			}
		}
		if unicast && ua != nil {
			if ua.Port != 5353 {
				r.Id = q.Id
				r.Question = q.Question
				b, _ = r.Pack()
			}
			_, _ = c.WriteTo(b, ua)
		} else {
			_, _ = c.WriteTo(b, group)
		}
	}
}

// announce manda a resposta sem pedido duas vezes (RFC 6762 secao 8.3, versao curta).
func (s *Info) announce() {
	ptr, srv, txt, a := s.records()
	m := new(dns.Msg)
	m.Response, m.Authoritative = true, true
	m.Answer = append([]dns.RR{ptr, srv, txt}, a...)
	b, err := m.Pack()
	if err != nil {
		return
	}
	go func() {
		for i := 0; i < 2; i++ {
			_, _ = s.rawConn.WriteTo(b, group)
			time.Sleep(time.Second)
		}
	}()
}
