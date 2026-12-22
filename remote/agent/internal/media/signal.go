package media

import (
	"fmt"
	"regexp"
	"strings"
)

// O audioserver segura um destes wakelocks enquanto manda som para a saida (e solta segundos depois
// de parar). Vale para qualquer app, inclusive os que tocam por caminho nativo, direto ou offload
// e nao aparecem em media_session nem em `dumpsys audio` (issue #45).
var reAudioLock = regexp.MustCompile(`(?m)^\s*PARTIAL_WAKE_LOCK\s+'(AudioMix|AudioDirectOut|AudioOffload|AudioDup|MmapPlayback)'`)

// Trava de tela: o app da frente pediu para a tela nao apagar, como fazem os players de video.
var reScreenLock = regexp.MustCompile(`(?m)^\s*(?:FULL|SCREEN_BRIGHT|SCREEN_DIM)_WAKE_LOCK\s+'`)

// AudioLock diz, por `dumpsys power`, se ha som saindo do aparelho.
func AudioLock(power string) bool { return reAudioLock.MatchString(power) }

// Signal procura um sinal de reproducao, do mais barato ao mais caro, e devolve qual achou
// ("" = nada tocando). Foco de audio fica de fora: muitos apps o mantem com o video pausado.
func Signal(dump func(args ...string) (string, error)) (string, error) {
	power, err := dump("power")
	if err != nil {
		return "", fmt.Errorf("dumpsys power: %w", err)
	}
	if AudioLock(power) {
		return "som saindo", nil
	}
	out, err := dump("media_session")
	if err != nil {
		return "", fmt.Errorf("dumpsys media_session: %w", err)
	}
	if Active(out) {
		return "sessao de midia ativa", nil
	}
	if out, err = dump("audio"); err != nil {
		return "", fmt.Errorf("dumpsys audio: %w", err)
	}
	if AudioPlaying(out) {
		return "player de audio ativo", nil
	}
	if reScreenLock.MatchString(power) {
		if out, err = dump("window", "displays"); err != nil {
			return "", fmt.Errorf("dumpsys window: %w", err)
		}
		if m := reFocus.FindStringSubmatch(out); m != nil && !isLauncher(m[1]) {
			return "tela mantida acesa por " + AppName(m[1]), nil
		}
	}
	return "", nil
}

// isLauncher: a tela inicial parada nao conta como uso, mesmo que segure a tela acesa.
func isLauncher(pkg string) bool {
	return pkg == "com.spocky.projengmenu" || strings.Contains(pkg, "launcher")
}
