package media

import (
	"errors"
	"strings"
	"testing"
)

const (
	noLocks  = "  mWakefulness=Awake\nWake Locks: size=1\n  PARTIAL_WAKE_LOCK              'hy300d' ACQ=-1m2s (uid=0)\n"
	audioMix = "Wake Locks: size=1\n  PARTIAL_WAKE_LOCK              'AudioMix' ACQ=-12m33s120ms (uid=1041 ws=WorkSource{10065})\n"
	screen   = "Wake Locks: size=1\n  SCREEN_BRIGHT_WAKE_LOCK        'WindowManager' ON_AFTER_RELEASE ACQ=-3m2s (uid=1000 ws=WorkSource{10065})\n"
	prime    = "  mCurrentFocus=Window{1 u0 com.amazon.amazonvideo.livingroom/com.amazon.ignition.IgnitionActivity}\n"
	home     = "  mCurrentFocus=Window{1 u0 com.spocky.projengmenu/com.spocky.projengmenu.ui.home.MainActivity}\n"
	paused   = "package=com.amazon.amazonvideo.livingroom\n state=PlaybackState {state=2, position=1}\n"
	native   = "  AudioPlaybackConfiguration piid:7 type:OpenSL ES AudioPlayer (Buffer Queue) u/pid:10065/5782 state:started attr:AudioAttributes: usage=USAGE_UNKNOWN content=CONTENT_TYPE_UNKNOWN\n"
)

func TestSignal(t *testing.T) {
	for name, c := range map[string]struct {
		dumps map[string]string
		want  string // trecho do sinal; "" = nada tocando
	}{
		"prime sem sessao, som nativo no mixer": {map[string]string{"power": audioMix}, "som"},
		"player nativo sem usage":               {map[string]string{"power": noLocks, "audio": native}, "player"},
		"sessao ativa":                          {map[string]string{"power": noLocks, "media_session": strings.Replace(paused, "state=2", "state=3", 1)}, "sessao"},
		"video mudo segura a tela":              {map[string]string{"power": screen, "media_session": paused, "window displays": prime}, "Prime Video"},
		"pausado e sem trava":                   {map[string]string{"power": noLocks, "media_session": paused, "window displays": prime}, ""},
		"launcher segurando a tela":             {map[string]string{"power": screen, "window displays": home}, ""},
	} {
		got, err := Signal(func(a ...string) (string, error) { return c.dumps[strings.Join(a, " ")], nil })
		if err != nil || (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: sinal %q (%v), queria %q", name, got, err, c.want)
		}
	}
}

func TestSignalErroNaoViraParado(t *testing.T) {
	_, err := Signal(func(a ...string) (string, error) {
		if a[0] == "audio" {
			return "", errors.New("tempo esgotado")
		}
		return noLocks, nil
	})
	if err == nil {
		t.Fatal("dumpsys que falha nao pode passar por 'nada tocando'")
	}
}
