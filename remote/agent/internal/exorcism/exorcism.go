// Package exorcism: remove (desativa, reversivel) malware e bloatware ja documentados do HY300.
// So mexe em pacotes desta lista; nada de pacotes arbitrarios vindos do painel.
package exorcism

import (
	"context"
	"errors"
	"strings"
)

type Kind string

const (
	Malware  Kind = "malware"  // adware, telemetria, instalador silencioso
	Vendor   Kind = "vendor"   // fabricante/OTA (atualizacoes que podem reinstalar o lixo)
	Optional Kind = "optional" // pesado mas legitimo (Google, Chrome…): usuario decide
)

type Threat struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Kind    Kind   `json:"kind"`
	Why     string `json:"why"`
	Default bool   `json:"default"` // marcado por padrao no painel
}

// Known: documentado no HY300 (RK3326, Android 11). Tudo via pm disable-user: reversivel.
var Known = []Threat{
	{"com.adups.fota", "Adups FOTA", Malware, "Telemetria e atualizações remotas da Adups, conhecida por coletar dados e instalar apps sem aviso", true},
	{"com.android.fungo", "fungo", Malware, "Processo suspeito disfarçado de sistema (ligado à Tencent), roda em segundo plano", true},
	{"com.android.toofifi", "toofifi", Malware, "Adware disfarçado de componente do Android", true},
	{"com.fotas.wanapp", "wanapp", Malware, "Telemetria/FOTA do fabricante com acesso amplo ao sistema", true},
	{"com.xintu.systemadplayer", "System Ad Player", Malware, "Injeta propaganda no sistema", true},
	{"com.chiptrip.xapkinstall", "XAPK Install", Malware, "Instalador silencioso de apps", true},
	{"android.rockchip.update.service", "Rockchip Update", Vendor, "Atualização OTA do fabricante: pode reinstalar o que foi removido", true},
	{"com.DeviceTest", "Device Test", Vendor, "App de teste de fábrica, sem uso para o dono", true},
	{"com.rockchips.mediacenter", "Media Center", Vendor, "Media center pesado do fabricante", false},
	{"com.android.egg", "Easter egg", Vendor, "Brincadeira do Android, só ocupa espaço", false},
	{"com.google.android.gms", "Google Play Services", Optional, "Usa ~280 MB de RAM (de 1 GB). Sem ele, a Play Store e alguns apps param", false},
	{"com.google.android.gsf", "Google Services Framework", Optional, "Par do Play Services; desative junto", false},
	{"com.google.android.youtube.tv", "YouTube (TV)", Optional, "Pesado neste aparelho; alternativa leve: Flow (F-Droid)", false},
	{"com.android.chrome", "Chrome", Optional, "Navegador pesado para 1 GB de RAM. O painel não precisa dele (o telão dos jogos abre no app do projetor)", false},
}

func find(pkg string) (Threat, bool) {
	for _, t := range Known {
		if t.Package == pkg {
			return t, true
		}
	}
	return Threat{}, false
}

// Status de cada ameaca neste aparelho.
type Status struct {
	Threat
	Installed bool `json:"installed"`
	Active    bool `json:"active"` // instalado e habilitado (= ainda "assombrando")
}

type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

func pkgs(out []byte) map[string]bool {
	m := map[string]bool{}
	for _, l := range strings.Split(string(out), "\n") {
		if p := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "package:")); p != "" {
			m[p] = true
		}
	}
	return m
}

// Scan cruza a lista com os pacotes do aparelho.
func Scan(ctx context.Context, run Runner) ([]Status, error) {
	all, err := run(ctx, "pm", "list", "packages")
	if err != nil {
		return nil, err
	}
	dis, _ := run(ctx, "pm", "list", "packages", "-d")
	inst, off := pkgs(all), pkgs(dis)
	out := make([]Status, 0, len(Known))
	for _, t := range Known {
		out = append(out, Status{Threat: t, Installed: inst[t.Package], Active: inst[t.Package] && !off[t.Package]})
	}
	return out, nil
}

// Apply desativa (disable=true) ou reativa pacotes da lista. Devolve os que falharam.
func Apply(ctx context.Context, run Runner, packages []string, disable bool) (failed []string, err error) {
	for _, p := range packages {
		if _, ok := find(p); !ok {
			return nil, errors.New("pacote fora da lista conhecida: " + p)
		}
	}
	for _, p := range packages {
		var out []byte
		var e error
		if disable {
			out, e = run(ctx, "pm", "disable-user", "--user", "0", p)
			_, _ = run(ctx, "am", "force-stop", p)
		} else {
			out, e = run(ctx, "pm", "enable", p)
		}
		if e != nil || strings.Contains(string(out), "Exception") || strings.Contains(string(out), "Error") {
			failed = append(failed, p)
		}
	}
	return failed, nil
}
