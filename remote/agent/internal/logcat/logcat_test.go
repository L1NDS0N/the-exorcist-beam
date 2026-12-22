package logcat

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"
)

func TestParse(t *testing.T) {
	l, ok := Parse("12-22 10:07:39.123  5782  5790 W MediaCodec: buffer: atrasado")
	if !ok || l != (Line{Time: "12-22 10:07:39.123", PID: 5782, Level: "W", Tag: "MediaCodec", Msg: "buffer: atrasado"}) {
		t.Fatalf("%+v %v", l, ok)
	}
	if l, ok := Parse("12-22 10:07:39.123  5782  5790 I vendor:hal  : "); !ok || l.Tag != "vendor:hal" || l.Msg != "" {
		t.Fatalf("tag com dois-pontos: %+v %v", l, ok)
	}
	for _, s := range []string{"--------- beginning of main", "", "lixo"} {
		if _, ok := Parse(s); ok {
			t.Errorf("%q nao e uma linha", s)
		}
	}
}

func TestArgs(t *testing.T) {
	a, err := Args("W", "")
	if err != nil || strings.Join(a, " ") != "-v threadtime -T 200 *:W" {
		t.Fatal(a, err)
	}
	if a, err = Args("I", "12-22 10:07:39.123"); err != nil || a[3] != "12-22 10:07:39.123" {
		t.Fatal(a, err)
	}
	for _, bad := range [][2]string{{"", ""}, {"X", ""}, {"I -c", ""}, {"I", "-c"}, {"I", "12-22 10:07:39.123 -c"}} {
		if _, err := Args(bad[0], bad[1]); err == nil {
			t.Errorf("deveria recusar %v", bad)
		}
	}
}

func TestStreamDizOApp(t *testing.T) {
	proc := fstest.MapFS{"9012/cmdline": {Data: []byte("com.amazon.amazonvideo.livingroom\x00")}}
	in := "--------- beginning of main\n12-22 10:07:39.123  9012  9012 I Player: play\n12-22 10:07:39.124  77  77 E init: x\n"
	var got []Line
	Stream(context.Background(), strings.NewReader(in), proc, func(l []Line) { got = append(got, l...) })
	if len(got) != 2 || got[0].App != "com.amazon.amazonvideo.livingroom" || got[1].App != "" {
		t.Fatalf("%+v", got)
	}
}
