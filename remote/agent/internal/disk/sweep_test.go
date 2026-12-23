package disk

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSweepSoApagaSobras(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"upload.apk", "fdroid-org.x.apk", "users.json", "outro.apk", "games.json.corrompido", "novo.json.corrompido"} {
		if err := os.WriteFile(filepath.Join(d, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll(filepath.Join(d, "splits-1", "a"), 0o700)
	now := time.Now()
	_ = os.Chtimes(filepath.Join(d, "games.json.corrompido"), now, now.Add(-40*24*time.Hour))
	n := Sweep(now, Leftover{Dir: d, Patterns: []string{"upload.apk", "fdroid-*.apk", "splits-*"}},
		Leftover{Dir: d, Patterns: []string{"*.corrompido"}, Old: 30 * 24 * time.Hour}, Leftover{Dir: "", Patterns: []string{"*"}})
	left, _ := os.ReadDir(d)
	if n != 4 || len(left) != 3 {
		t.Fatalf("apagou %d, ficaram %v", n, left)
	}
}
