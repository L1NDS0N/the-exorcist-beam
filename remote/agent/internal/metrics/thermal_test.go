package metrics

import (
	"testing"
	"testing/fstest"
)

func TestReadThermal(t *testing.T) {
	fsys := fstest.MapFS{
		"class/thermal/thermal_zone0/type": {Data: []byte("soc-thermal\n")},
		"class/thermal/thermal_zone0/temp": {Data: []byte("52300\n")},
		"class/thermal/thermal_zone1/type": {Data: []byte("gpu-thermal\n")},
		"class/thermal/thermal_zone1/temp": {Data: []byte("lixo\n")}, // ilegivel: deve ser ignorada
		"class/thermal/thermal_zone2/temp": {Data: []byte("40000")},  // sem type: usa o nome do dir
	}
	got, err := ReadThermal(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := []Zone{{"soc-thermal", 52.3}, {"thermal_zone2", 40}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("zona %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestReadThermalSemSensores(t *testing.T) {
	got, err := ReadThermal(fstest.MapFS{})
	if err != nil || len(got) != 0 {
		t.Fatalf("esperava vazio sem erro, got %v, %v", got, err)
	}
}
