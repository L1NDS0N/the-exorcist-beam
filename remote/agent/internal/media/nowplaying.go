// Package media descobre o que esta em primeiro plano e o que esta tocando.
package media

import (
	"regexp"
	"strings"
)

// NowPlaying descreve o app em primeiro plano e a midia ativa.
type NowPlaying struct {
	Package string `json:"package"`
	App     string `json:"app"`
	Title   string `json:"title"`
	Playing bool   `json:"playing"`
	// Session: ha sessao de midia tocando ou pausada (o painel so mostra os controles de midia entao)
	Session bool   `json:"session"`
	Paused  bool   `json:"paused"`
	Artist  string `json:"artist,omitempty"`
}

// Nomes amigaveis dos apps conhecidos do HY300.
var appNames = map[string]string{
	"io.github.aedev.flow":              "Flow",
	"com.amazon.amazonvideo.livingroom": "Prime Video",
	"com.spocky.projengmenu":            "Projectivy",
	"org.fdroid.fdroid":                 "F-Droid",
	"org.smarttube.stable":              "SmartTube",
}

// AppName devolve o nome amigavel (ou o pacote).
func AppName(pkg string) string {
	if n, ok := appNames[pkg]; ok {
		return n
	}
	return pkg
}

var (
	reFocus   = regexp.MustCompile(`mCurrentFocus=Window\{\S+ \S+ ([\w.]+)/`)
	reSession = regexp.MustCompile(`package=([\w.]+)`)
	reState   = regexp.MustCompile(`state=PlaybackState \{state=(\d+)`)
	reDescFull = regexp.MustCompile(`description=([^,\n]*)(?:,([^,\n]*))?`)
)

func clean(s string) string {
	s = strings.TrimSpace(s)
	if s == "null" {
		return ""
	}
	return s
}

// Parse combina `dumpsys window` (foco) e `dumpsys media_session`.
// Prefere a sessao que esta tocando (state=3); se nenhuma, usa o app em foco.
func Parse(window, sessions string) NowPlaying {
	np := NowPlaying{}
	if m := reFocus.FindStringSubmatch(window); m != nil {
		np.Package = m[1]
	}
	// Cada sessao comeca numa linha com "package=". Primeiro procura uma tocando (3); se nao
	// houver, uma pausada (2).
	blocks := reSession.FindAllStringSubmatchIndex(sessions, -1)
	for _, want := range []string{"3", "2"} {
		for i, b := range blocks {
			end := len(sessions)
			if i+1 < len(blocks) {
				end = blocks[i+1][0]
			}
			block := sessions[b[0]:end]
			st := reState.FindStringSubmatch(block)
			if st == nil || st[1] != want {
				continue
			}
			np.Package = sessions[b[2]:b[3]]
			np.Session = true
			np.Playing = want == "3"
			np.Paused = want == "2"
			if d := reDescFull.FindStringSubmatch(block); d != nil {
				if t := clean(d[1]); t != "" {
					np.Title = t
				}
				np.Artist = clean(d[2])
			}
			break
		}
		if np.Session {
			break
		}
	}
	np.App = AppName(np.Package)
	return np
}

// activeStates sao os estados de PlaybackState que contam como "em uso": tocando (3),
// avancando/voltando (4/5), carregando (6) e pulando de faixa (8). Entre um episodio e outro,
// ou carregando o proximo, apps como o Prime Video passam por 6/8 por alguns segundos.
var activeStates = map[string]bool{"3": true, "4": true, "5": true, "6": true, "8": true}

// Active diz se alguma sessao de `dumpsys media_session` esta tocando ou prestes a tocar.
func Active(sessions string) bool {
	for _, m := range reState.FindAllStringSubmatch(sessions, -1) {
		if activeStates[m[1]] {
			return true
		}
	}
	return false
}

var reAudioPlayer = regexp.MustCompile(`(?m)^\s*AudioPlaybackConfiguration .*state:started.*usage=(USAGE_MEDIA|USAGE_GAME|USAGE_UNKNOWN)\b`)

// AudioPlaying le `dumpsys audio`: algum player de midia/jogo com state:started.
// Pega apps que tocam sem publicar sessao de midia. USAGE_UNKNOWN conta: players nativos
// (OpenSL ES, comum em apps de TV) muitas vezes nao dizem para que servem.
func AudioPlaying(audio string) bool { return reAudioPlayer.MatchString(audio) }
