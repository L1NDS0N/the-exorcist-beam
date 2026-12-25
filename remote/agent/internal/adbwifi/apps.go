package adbwifi

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Abrir um app do celular na tela virtual (#7), com o espelho ja no ar. Vai pelo
// proprio adb (am start --display) e nao pelo canal de controle do scrcpy, que
// continua desligado: nada muda no espelho quando ninguem escolhe um app.

const listLaunchers = "cmd package query-activities --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER"

var (
	displayRe   = regexp.MustCompile(`New display: .*\(id=(\d+)\)`)
	componentRe = regexp.MustCompile(`^[A-Za-z0-9_.]+/[A-Za-z0-9_.$]+$`)
)

// displayID acha no log do scrcpy o numero da tela virtual ("" = a linha nao e essa).
func displayID(line string) string {
	if m := displayRe.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return ""
}

// parseLaunchers tira do cmd package os componentes que tem icone no celular.
func parseLaunchers(out string) []string {
	apps := []string{}
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); componentRe.MatchString(l) && !slices.Contains(apps, l) {
			apps = append(apps, l)
		}
	}
	slices.Sort(apps)
	return apps
}

// OpenApp abre na tela virtual um dos apps listados em Status.Apps.
func (m *Manager) OpenApp(app string) error {
	m.mu.Lock()
	display, shell, ok := m.display, m.shell, slices.Contains(m.apps, app)
	m.mu.Unlock()
	if shell == nil || display == "" {
		return errors.New("comece o espelho antes de escolher o app")
	}
	if !ok {
		return errors.New("esse app não está no celular")
	}
	// componentRe ja barrou aspas e espacos; as aspas simples protegem o $ de classe interna
	out, err := shell(fmt.Sprintf("am start --display %s -n '%s'", display, app))
	if err == nil && strings.Contains(out, "Error") {
		err = errors.New(strings.TrimSpace(out))
	}
	if err != nil {
		return fmt.Errorf("o celular não abriu o app: %w", err)
	}
	return nil
}

// ready guarda a tela virtual e lista os apps do celular; ate la o painel nao oferece a escolha.
func (m *Manager) ready(display string, shell func(string) (string, error)) {
	out, err := shell(listLaunchers)
	if err != nil {
		return
	}
	m.mu.Lock()
	m.display, m.shell, m.apps = display, shell, parseLaunchers(out)
	m.mu.Unlock()
}

func (m *Manager) forgetApps() {
	m.mu.Lock()
	m.display, m.shell, m.apps = "", nil, nil
	m.mu.Unlock()
}
