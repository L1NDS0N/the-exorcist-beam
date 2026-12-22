package media

import "testing"

func TestActiveEstados(t *testing.T) {
	for st, want := range map[string]bool{"0": false, "1": false, "2": false, "3": true, "4": true, "5": true, "6": true, "7": false, "8": true} {
		s := "  package=com.amazon.amazonvideo.livingroom\n    state=PlaybackState {state=" + st + ", position=1}\n"
		if Active(s) != want {
			t.Errorf("state=%s: quer %v", st, want)
		}
	}
	two := "package=a\n state=PlaybackState {state=2, position=1}\npackage=b\n state=PlaybackState {state=6, position=0}\n"
	if !Active(two) {
		t.Error("qualquer sessao ativa conta")
	}
}

func TestAudioPlaying(t *testing.T) {
	on := "  AudioPlaybackConfiguration piid:15 type:android.media.SoundPool u/pid:1000/395 state:idle attr:AudioAttributes: usage=USAGE_ASSISTANCE_SONIFICATION content=CONTENT_TYPE_SONIFICATION\n" +
		"  AudioPlaybackConfiguration piid:103 type:android.media.AudioTrack u/pid:10065/5782 state:started attr:AudioAttributes: usage=USAGE_MEDIA content=CONTENT_TYPE_UNKNOWN flags=0xA00\n"
	if !AudioPlaying(on) {
		t.Error("player de midia started deveria contar")
	}
	off := "  AudioPlaybackConfiguration piid:103 type:android.media.AudioTrack u/pid:10065/5782 state:paused attr:AudioAttributes: usage=USAGE_MEDIA\n" +
		"  AudioPlaybackConfiguration piid:9 type:android.media.SoundPool u/pid:1000/395 state:started attr:AudioAttributes: usage=USAGE_ASSISTANCE_SONIFICATION\n" +
		"12-21 23:23:44:539 player piid:31 state:started\n"
	if AudioPlaying(off) {
		t.Error("pausado, som de sistema e historico nao contam")
	}
}
