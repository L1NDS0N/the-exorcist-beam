package logbuf

import (
	"fmt"
	"log"
	"strings"
	"testing"
)

func TestGuardaSoAsUltimas(t *testing.T) {
	b := &Buffer{Max: 3}
	l := log.New(b, "", 0)
	for i := range 5 {
		l.Printf("linha %d", i)
	}
	if got := strings.Join(b.Lines(), "|"); got != "linha 4|linha 3|linha 2" {
		t.Fatal(got)
	}
	fmt.Fprint(b, strings.Repeat("x", 2000))
	if n := len(b.Lines()[0]); n > 510 {
		t.Fatal("linha longa nao foi cortada", n)
	}
}
