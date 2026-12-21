// Package assistant: ferramentas (lista fechada) que o assistente de IA do painel pode chamar.
// O loop do modelo roda no navegador, com a chave do proprio usuario; aqui so validamos e
// executamos. Nada de shell livre: cada ferramenta vira um comando fixo, com argumentos validados.
// Ferramentas que alteram o aparelho (Mutating) so rodam depois de "Permitir" na tela do projetor.
package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/exorcism"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/metrics"
)

// Runner executa um programa sem shell.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// Deps sao as conexoes com o aparelho.
type Deps struct {
	Run  Runner
	Proc fs.FS // /proc
	Sys  fs.FS // /sys
}

// Tool descreve uma ferramenta no formato "function" do tool calling compativel com OpenAI.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	Mutating    bool           `json:"mutating"` // exige confirmacao no projetor
}

func obj(props map[string]any, req ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	m := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(req) > 0 {
		m["required"] = req
	}
	return m
}

var pkgParam = map[string]any{"type": "string", "description": "nome do pacote Android, ex.: com.adups.fota"}
var reasonParam = map[string]any{"type": "string", "description": "motivo curto, mostrado ao usuário na tela do projetor"}

// Optimizations documentadas para o HY300 (RK3326, Android 11, 1 GB de RAM).
var Optimizations = map[string]struct {
	Label string
	Cmds  [][]string
}{
	"animacoes_zero": {"Desligar animações (mais fluido)", [][]string{
		{"settings", "put", "global", "window_animation_scale", "0"},
		{"settings", "put", "global", "transition_animation_scale", "0"},
		{"settings", "put", "global", "animator_duration_scale", "0"},
	}},
	"logd_256k": {"Reduzir o buffer de log para 256K (menos RAM)", [][]string{
		{"setprop", "persist.logd.size", "256K"},
	}},
	"app_freezer": {"Ligar o congelador de apps em cache (menos CPU em segundo plano; vale após reiniciar)", [][]string{
		{"device_config", "put", "activity_manager_native_boot", "use_freezer", "true"},
	}},
}

// Tools: a lista fechada.
var Tools = []Tool{
	{Name: "listar_pacotes", Description: "Lista pacotes instalados no projetor. filtro: habilitados, desabilitados, terceiros ou todos.",
		Parameters: obj(map[string]any{"filtro": map[string]any{"type": "string", "enum": []string{"habilitados", "desabilitados", "terceiros", "todos"}}}, "filtro")},
	{Name: "memoria", Description: "Resumo de memória: /proc/meminfo e os processos que mais usam RAM (dumpsys meminfo).", Parameters: obj(nil)},
	{Name: "processos", Description: "Os 15 processos com mais memória residente.", Parameters: obj(nil)},
	{Name: "temperatura", Description: "Temperaturas dos sensores (°C).", Parameters: obj(nil)},
	{Name: "estado_exorcismo", Description: "Estado dos malwares e bloatwares já documentados do HY300 (instalado/ativo).", Parameters: obj(nil)},
	{Name: "desativar_pacote", Mutating: true, Description: "Desativa um pacote (pm disable-user, reversível). Pede confirmação na tela do projetor.",
		Parameters: obj(map[string]any{"pacote": pkgParam, "motivo": reasonParam}, "pacote", "motivo")},
	{Name: "reativar_pacote", Mutating: true, Description: "Reativa um pacote desativado (pm enable). Pede confirmação no projetor.",
		Parameters: obj(map[string]any{"pacote": pkgParam, "motivo": reasonParam}, "pacote", "motivo")},
	{Name: "forcar_parada", Mutating: true, Description: "Força a parada de um app (am force-stop). Pede confirmação no projetor.",
		Parameters: obj(map[string]any{"pacote": pkgParam, "motivo": reasonParam}, "pacote", "motivo")},
	{Name: "otimizar", Mutating: true, Description: "Aplica uma otimização documentada: animacoes_zero, logd_256k ou app_freezer. Pede confirmação no projetor.",
		Parameters: obj(map[string]any{"opcao": map[string]any{"type": "string", "enum": []string{"animacoes_zero", "logd_256k", "app_freezer"}}, "motivo": reasonParam}, "opcao", "motivo")},
}

// Protected: nunca desativar/parar (o aparelho pararia de funcionar ou perderia o painel).
var Protected = map[string]bool{
	"android": true, "com.android.systemui": true, "com.android.settings": true, "com.android.phone": true,
	"com.android.shell": true, "com.android.packageinstaller": true, "com.android.permissioncontroller": true,
	"com.android.inputmethod.latin": true, "com.android.tv.settings": true, "io.hy300.painel": true,
	"com.android.launcher3": true, "com.android.providers.settings": true, "com.android.keychain": true,
}

func isProtected(p string) bool {
	return Protected[p] || strings.HasPrefix(p, "com.android.providers.")
}

// Call e uma chamada ja validada.
type Call struct {
	Tool   Tool
	Pkg    string
	Opt    string
	Reason string
}

func find(name string) (Tool, bool) {
	for _, t := range Tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// Validate confere nome e argumentos (nada passa sem estar na lista).
func Validate(name string, raw json.RawMessage) (Call, error) {
	t, ok := find(name)
	if !ok {
		return Call{}, fmt.Errorf("ferramenta desconhecida: %q", name)
	}
	args := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &args); err != nil {
			return Call{}, errors.New("argumentos inválidos (esperado objeto JSON)")
		}
	}
	props, _ := t.Parameters["properties"].(map[string]any)
	for k := range args {
		if _, ok := props[k]; !ok {
			return Call{}, fmt.Errorf("argumento não permitido: %q", k)
		}
	}
	str := func(k string) (string, error) {
		v, ok := args[k].(string)
		if !ok || strings.TrimSpace(v) == "" {
			return "", fmt.Errorf("falta o argumento %q", k)
		}
		return strings.TrimSpace(v), nil
	}
	c := Call{Tool: t}
	var err error
	switch name {
	case "listar_pacotes":
		if c.Opt, err = str("filtro"); err != nil {
			return c, err
		}
		if _, ok := filters[c.Opt]; !ok {
			return c, fmt.Errorf("filtro inválido: %q", c.Opt)
		}
	case "desativar_pacote", "reativar_pacote", "forcar_parada":
		if c.Pkg, err = str("pacote"); err != nil {
			return c, err
		}
		if !apps.ValidPackage(c.Pkg) {
			return c, fmt.Errorf("nome de pacote inválido: %q", c.Pkg)
		}
		if name != "reativar_pacote" && isProtected(c.Pkg) {
			return c, fmt.Errorf("pacote protegido (essencial ao sistema): %s", c.Pkg)
		}
	case "otimizar":
		if c.Opt, err = str("opcao"); err != nil {
			return c, err
		}
		if _, ok := Optimizations[c.Opt]; !ok {
			return c, fmt.Errorf("otimização desconhecida: %q", c.Opt)
		}
	}
	if t.Mutating {
		if c.Reason, err = str("motivo"); err != nil {
			return c, err
		}
		if r := []rune(c.Reason); len(r) > 160 {
			c.Reason = string(r[:160]) + "…"
		}
	}
	return c, nil
}

var filters = map[string][]string{
	"habilitados": {"-e"}, "desabilitados": {"-d"}, "terceiros": {"-3"}, "todos": nil,
}

// Describe e o texto da acao, para a tela de confirmacao.
func (c Call) Describe() string {
	switch c.Tool.Name {
	case "desativar_pacote":
		return "Desativar " + c.Pkg
	case "reativar_pacote":
		return "Reativar " + c.Pkg
	case "forcar_parada":
		return "Forçar parada de " + c.Pkg
	case "otimizar":
		return Optimizations[c.Opt].Label
	}
	return c.Tool.Name
}

func failed(out []byte, err error) error {
	if err != nil {
		return err
	}
	s := string(out)
	if strings.Contains(s, "Exception") || strings.Contains(s, "Error") {
		return errors.New(strings.TrimSpace(firstLines(s, 3)))
	}
	return nil
}

func firstLines(s string, n int) string {
	l := strings.Split(s, "\n")
	if len(l) > n {
		l = l[:n]
	}
	return strings.Join(l, "\n")
}

// Exec roda uma chamada validada. Para Mutating, quem chama ja obteve "Permitir" no projetor.
func Exec(ctx context.Context, d Deps, c Call) (any, error) {
	switch c.Tool.Name {
	case "listar_pacotes":
		out, err := d.Run(ctx, "pm", append([]string{"list", "packages"}, filters[c.Opt]...)...)
		if err != nil {
			return nil, err
		}
		var list []string
		for _, l := range strings.Split(string(out), "\n") {
			if p := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "package:")); p != "" {
				list = append(list, p)
			}
		}
		return map[string]any{"filtro": c.Opt, "pacotes": list}, nil
	case "memoria":
		m, _ := metrics.ReadMem(d.Proc)
		out, _ := d.Run(ctx, "dumpsys", "meminfo", "-s")
		return map[string]any{"resumo": m, "dumpsys": firstLines(string(out), 40)}, nil
	case "processos":
		return metrics.TopProcs(d.Proc, 15)
	case "temperatura":
		return metrics.ReadThermal(d.Sys)
	case "estado_exorcismo":
		return exorcism.Scan(ctx, exorcism.Runner(d.Run))
	case "desativar_pacote":
		if err := failed(d.Run(ctx, "pm", "disable-user", "--user", "0", c.Pkg)); err != nil {
			return nil, err
		}
		_, _ = d.Run(ctx, "am", "force-stop", c.Pkg)
		return map[string]any{"feito": c.Describe(), "desfazer": "reativar_pacote"}, nil
	case "reativar_pacote":
		if err := failed(d.Run(ctx, "pm", "enable", c.Pkg)); err != nil {
			return nil, err
		}
		return map[string]any{"feito": c.Describe()}, nil
	case "forcar_parada":
		if err := failed(d.Run(ctx, "am", "force-stop", c.Pkg)); err != nil {
			return nil, err
		}
		return map[string]any{"feito": c.Describe()}, nil
	case "otimizar":
		for _, cmd := range Optimizations[c.Opt].Cmds {
			if err := failed(d.Run(ctx, cmd[0], cmd[1:]...)); err != nil {
				return nil, err
			}
		}
		return map[string]any{"feito": c.Describe()}, nil
	}
	return nil, errors.New("ferramenta sem execução")
}
