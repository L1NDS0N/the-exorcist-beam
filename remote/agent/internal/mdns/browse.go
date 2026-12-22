package mdns

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/ipv4"
)

// Found e uma instancia achada por Browse.
type Found struct {
	Instance string // ex.: "adb-ZY22ABC-xyz"
	Addr     string // ip:porta
}

// Browse procura instancias de service (ex.: "_adb-tls-pairing._tcp") por
// consulta mDNS "legada" (porta efemera, resposta unicast; RFC 6762 6.7),
// sem disputar a porta 5353 com o mdnsd. Repete a consulta a cada segundo.
func Browse(ctx context.Context, service string, wait time.Duration) ([]Found, error) {
	name := dns.Fqdn(strings.TrimSuffix(service, ".") + ".local")
	c, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, err
	}
	defer c.Close()
	q := new(dns.Msg)
	q.SetQuestion(name, dns.TypePTR)
	q.RecursionDesired = false
	q.Question[0].Qclass |= 1 << 15 // QU: pede resposta unicast
	b, _ := q.Pack()
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			sendAll(c, b)
			select {
			case <-ctx.Done():
				c.Close()
				return
			case <-t.C:
			}
		}
	}()
	srv := map[string]*dns.SRV{}
	ips := map[string]net.IP{}
	var order []string
	buf := make([]byte, 9000)
	for {
		n, from, err := c.ReadFrom(buf)
		if err != nil {
			break
		}
		m := new(dns.Msg)
		if m.Unpack(buf[:n]) != nil {
			continue
		}
		for _, rr := range append(m.Answer, m.Extra...) {
			switch r := rr.(type) {
			case *dns.PTR:
				if strings.EqualFold(r.Hdr.Name, name) && srv[r.Ptr] == nil {
					srv[r.Ptr] = nil
					order = append(order, r.Ptr)
				}
			case *dns.SRV:
				if _, ok := srv[r.Hdr.Name]; !ok {
					order = append(order, r.Hdr.Name)
				}
				srv[r.Hdr.Name] = r
			case *dns.A:
				ips[strings.ToLower(r.Hdr.Name)] = r.A
			}
		}
		_ = from
	}
	var out []Found
	for _, inst := range order {
		s := srv[inst]
		if s == nil {
			continue
		}
		ip := ips[strings.ToLower(s.Target)]
		if ip == nil {
			continue
		}
		label := strings.TrimSuffix(inst, "."+name)
		out = append(out, Found{Instance: strings.ReplaceAll(label, `\`, ""), Addr: net.JoinHostPort(ip.String(), strconv.Itoa(int(s.Port)))})
	}
	return out, nil
}

// sendAll manda a consulta por todas as interfaces multicast (no PC com VPN o
// multicast padrao sairia pela interface errada).
func sendAll(c net.PacketConn, b []byte) {
	p := ipv4.NewPacketConn(c)
	ifs, _ := net.Interfaces()
	sent := false
	for i := range ifs {
		f := ifs[i]
		if f.Flags&net.FlagUp == 0 || f.Flags&net.FlagMulticast == 0 || f.Flags&net.FlagLoopback != 0 {
			continue
		}
		if p.SetMulticastInterface(&f) == nil {
			if _, err := c.WriteTo(b, group); err == nil {
				sent = true
			}
		}
	}
	if !sent {
		_, _ = c.WriteTo(b, group)
	}
}
