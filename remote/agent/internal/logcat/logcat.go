// Package logcat transmite o log do Android ao vivo (issue #6).
//
// O projetor so filtra por nivel e descobre de qual app e cada linha; busca, filtro por
// tag/app, pausa e download ficam no navegador. O logcat so roda com a tela aberta.
package logcat

import (
	"bufio"
	"context"
	"errors"
	"io"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Line e uma linha do `logcat -v threadtime`.
type Line struct {
	Time  string `json:"t"` // "12-22 10:07:39.123", no relogio do projetor
	PID   int    `json:"pid"`
	Level string `json:"lv"` // V D I W E F
	Tag   string `json:"tag"`
	Msg   string `json:"msg"`
	App   string `json:"app"` // processo dono da linha; vazio se ja morreu
}

const (
	backlog  = "200" // linhas anteriores mostradas ao abrir
	maxMsg   = 2000
	maxBatch = 300
	flush    = 250 * time.Millisecond
	nameTTL  = 10 * time.Second // o Android reaproveita PIDs
)

var (
	reLine  = regexp.MustCompile(`^(\d\d-\d\d \d\d:\d\d:\d\d\.\d{3})\d*\s+(\d+)\s+\d+\s+([VDIWEF])\s+(.*?)\s*:(?: (.*))?$`)
	reSince = regexp.MustCompile(`^\d\d-\d\d \d\d:\d\d:\d\d\.\d{3}$`)
	reLevel = regexp.MustCompile(`^[VDIWEF]$`)
)

// Parse le uma linha; false para separadores ("--------- beginning of main") e lixo.
func Parse(s string) (Line, bool) {
	m := reLine.FindStringSubmatch(strings.TrimRight(s, "\r\n"))
	if m == nil {
		return Line{}, false
	}
	pid, _ := strconv.Atoi(m[2])
	msg := m[5]
	if len(msg) > maxMsg {
		msg = msg[:maxMsg] + "…"
	}
	return Line{Time: m[1], PID: pid, Level: m[3], Tag: m[4], Msg: strings.ToValidUTF8(msg, "")}, true
}

// Args monta a linha do logcat. since (hora da ultima linha vista) retoma apos uma queda.
func Args(level, since string) ([]string, error) {
	if !reLevel.MatchString(level) {
		return nil, errors.New("nível inválido")
	}
	from := backlog
	if since != "" {
		if !reSince.MatchString(since) {
			return nil, errors.New("hora inválida")
		}
		from = since
	}
	return []string{"-v", "threadtime", "-T", from, "*:" + level}, nil
}

// Stream le o logcat e entrega as linhas em lotes, ate ele acabar ou o ctx cair.
func Stream(ctx context.Context, r io.Reader, proc fs.FS, send func([]Line)) {
	lines := make(chan Line, maxBatch)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 4096), 64<<10)
		for sc.Scan() {
			l, ok := Parse(sc.Text())
			if !ok {
				continue
			}
			select {
			case lines <- l:
			case <-ctx.Done():
				return
			}
		}
	}()
	names := names{proc: proc, seen: map[int]name{}}
	t := time.NewTicker(flush)
	defer t.Stop()
	var batch []Line
	out := func() {
		if len(batch) > 0 {
			send(batch)
			batch = nil
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			out()
		case l, ok := <-lines:
			if !ok {
				out()
				return
			}
			l.App = names.of(l.PID)
			if batch = append(batch, l); len(batch) >= maxBatch {
				out()
			}
		}
	}
}

type name struct {
	v  string
	at time.Time
}

type names struct {
	proc fs.FS
	seen map[int]name
}

func (n names) of(pid int) string {
	c, ok := n.seen[pid]
	if ok && time.Since(c.at) < nameTTL {
		return c.v
	}
	b, _ := fs.ReadFile(n.proc, strconv.Itoa(pid)+"/cmdline")
	v, _, _ := strings.Cut(string(b), "\x00")
	if v == "" {
		v = c.v // morreu ha pouco: as ultimas linhas (o crash) ainda sao dele
	}
	n.seen[pid] = name{v, time.Now()}
	return v
}
