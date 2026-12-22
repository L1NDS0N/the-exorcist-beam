package adbwifi

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func pkt(pf uint64, data string) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint64(b, pf)
	binary.BigEndian.PutUint32(b[8:], uint32(len(data)))
	return append(b, data...)
}

func TestReadScrcpy(t *testing.T) {
	var s bytes.Buffer
	s.WriteString("h264")
	s.Write([]byte{0x80, 0, 0, 0, 0, 0, 5, 0, 0, 0, 2, 0xd0}) // sessao 1280x720
	s.Write(pkt(1<<62, "SPSPPS"))
	s.Write(pkt(1<<61|1234, "IDR"))
	s.Write(pkt(5678, "P"))
	out := make(chan Packet, 10)
	_ = readScrcpy(&s, 1, out)
	close(out)
	var got []string
	for p := range out {
		got = append(got, string(rune('0'+p.Type))+":"+string(p.Data))
		if p.Type == 2 && p.PTS != 1234 && p.PTS != 5678 {
			t.Fatal(p.PTS)
		}
	}
	if strings.Join(got, ",") != "1:SPSPPS,2:IDR,2:P" {
		t.Fatal(got)
	}
	if !strings.Contains(strings.Join(MirrorOpts{Audio: true}.args("0abc"), " "), "new_display=1280x720/160") {
		t.Fatal("args")
	}
}
