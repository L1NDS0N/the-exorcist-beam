package adbwifi

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"
)

func syncHeader(id string, n int) []byte {
	b := make([]byte, 8)
	copy(b, id)
	binary.LittleEndian.PutUint32(b[4:], uint32(n))
	return b
}

// Push envia data para remote (ex.: /data/local/tmp/x.jar) pelo servico sync:.
func (c *Conn) Push(data []byte, remote string, mode uint32) error {
	s, err := c.Open("sync:")
	if err != nil {
		return err
	}
	defer s.Close()
	spec := remote + "," + strconv.FormatUint(uint64(mode), 10)
	buf := append(syncHeader("SEND", len(spec)), spec...)
	for len(data) > 0 {
		k := min(len(data), 64*1024)
		buf = append(buf, syncHeader("DATA", k)...)
		buf = append(buf, data[:k]...)
		data = data[k:]
		if len(buf) >= 64*1024 {
			if _, err := s.Write(buf); err != nil {
				return err
			}
			buf = buf[:0]
		}
	}
	buf = append(buf, syncHeader("DONE", int(time.Now().Unix()))...)
	if _, err := s.Write(buf); err != nil {
		return err
	}
	h := make([]byte, 8)
	if _, err := io.ReadFull(s, h); err != nil {
		return err
	}
	switch string(h[:4]) {
	case "OKAY":
		_, _ = s.Write(syncHeader("QUIT", 0))
		return nil
	case "FAIL":
		m := make([]byte, min(binary.LittleEndian.Uint32(h[4:]), 1024))
		_, _ = io.ReadFull(s, m)
		return errors.New("adbwifi: push: " + string(m))
	}
	return fmt.Errorf("adbwifi: push: resposta %q", h[:4])
}
