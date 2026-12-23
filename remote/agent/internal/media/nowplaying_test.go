package media

import "testing"

const win = "  mCurrentFocus=Window{13d203f u0 io.github.aedev.flow/io.github.aedev.flow.MainActivity}\n"

const sess = `Sessions Stack - have 2 sessions:
    projectivy com.spocky.projengmenu/x (userId=0)
      package=com.spocky.projengmenu
      state=PlaybackState {state=2, position=0}
      metadata: size=0, description=null
    flow io.github.aedev.flow/MediaSession (userId=0)
      package=io.github.aedev.flow
      state=PlaybackState {state=3, position=12000}
      metadata: size=5, description=Pôr do sol na praia, Canal X, null
`

func TestParseTocando(t *testing.T) {
	np := Parse(win, sess)
	want := NowPlaying{Package: "io.github.aedev.flow", App: "Flow", Title: "Pôr do sol na praia", Playing: true, Session: true, Artist: "Canal X"}
	if np != want {
		t.Fatalf("got %+v want %+v", np, want)
	}
}

func TestParseSoFoco(t *testing.T) {
	np := Parse("mCurrentFocus=Window{1 u0 com.amazon.amazonvideo.livingroom/com.amazon.ignition.IgnitionActivity}", "")
	if np.App != "Prime Video" || np.Playing {
		t.Fatalf("got %+v", np)
	}
}

func TestParsePausado(t *testing.T) {
	s := "      package=io.github.aedev.flow\n      state=PlaybackState {state=2, position=1}\n      metadata: size=3, description=Musica, Artista, null\n"
	np := Parse(win, s)
	if !np.Session || !np.Paused || np.Playing || np.Title != "Musica" || np.Artist != "Artista" {
		t.Fatalf("got %+v", np)
	}
	if np := Parse(win, ""); np.Session {
		t.Fatalf("sem sessao: got %+v", np)
	}
}
