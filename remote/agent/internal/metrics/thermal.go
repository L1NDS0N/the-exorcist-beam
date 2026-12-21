// Package metrics le metricas do sistema (temperatura, CPU, RAM).
package metrics

import (
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// Zone e uma zona termica: nome do sensor e temperatura em graus Celsius.
type Zone struct {
	Name    string  `json:"name"`
	Celsius float64 `json:"celsius"`
}

// ReadThermal le as zonas em <fsys>/class/thermal/thermal_zone*/{type,temp}.
// Recebe um fs.FS para permitir testes sem hardware (no aparelho: os.DirFS("/sys")).
func ReadThermal(fsys fs.FS) ([]Zone, error) {
	dirs, err := fs.Glob(fsys, "class/thermal/thermal_zone*")
	if err != nil {
		return nil, err
	}
	sort.Strings(dirs)
	zones := make([]Zone, 0, len(dirs))
	for _, d := range dirs {
		raw, err := fs.ReadFile(fsys, path.Join(d, "temp"))
		if err != nil {
			continue // sensor sem leitura: ignora
		}
		milli, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		if err != nil {
			continue
		}
		name := path.Base(d)
		if t, err := fs.ReadFile(fsys, path.Join(d, "type")); err == nil {
			name = strings.TrimSpace(string(t))
		}
		zones = append(zones, Zone{Name: name, Celsius: milli / 1000})
	}
	return zones, nil
}
