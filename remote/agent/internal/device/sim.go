package device

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing/fstest"
	"time"
)

// SimSys e SimProc imitam /sys e /proc do HY300 para o modo simulado.
func SimSys() fstest.MapFS {
	return fstest.MapFS{
		"class/thermal/thermal_zone0/type": {Data: []byte("soc-thermal")},
		"class/thermal/thermal_zone0/temp": {Data: []byte("82300")},
		"class/thermal/thermal_zone1/type": {Data: []byte("gpu-thermal")},
		"class/thermal/thermal_zone1/temp": {Data: []byte("83800")},
		"devices/system/cpu/cpu0/cpufreq/scaling_cur_freq": {Data: []byte("1512000")},
		"devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq": {Data: []byte("1512000")},
		"devices/system/cpu/cpu1/cpufreq/scaling_cur_freq": {Data: []byte("1008000")},
		"devices/system/cpu/cpu1/cpufreq/cpuinfo_max_freq": {Data: []byte("1512000")},
		"devices/system/cpu/cpu2/online":                   {Data: []byte("0")},
	}
}

func SimProc() fstest.MapFS {
	return fstest.MapFS{
		"meminfo":     {Data: []byte("MemTotal: 1015808 kB\nMemAvailable: 543744 kB\nSwapTotal: 762368 kB\nSwapFree: 560640 kB\n")},
		"uptime":      {Data: []byte("8040.55 30000.10\n")},
		"stat":        {Data: []byte("cpu 1000 0 500 8000 100 0 0 0 0 0\ncpu0 500 0 250 4000 50 0 0 0 0 0\ncpu1 500 0 250 4000 50 0 0 0 0 0\n")},
		"7023/cmdline": {Data: []byte("io.github.aedev.flow\x00")},
		"7023/status":  {Data: []byte("VmRSS:\t165888 kB\n")},
		"7023/smaps_rollup": {Data: []byte("Pss: 98304 kB\n")},
		"3341/cmdline": {Data: []byte("com.spocky.projengmenu\x00")},
		"3341/status":  {Data: []byte("VmRSS:\t141312 kB\n")},
		"3341/smaps_rollup": {Data: []byte("Pss: 112640 kB\n")},
		"9012/cmdline": {Data: []byte("com.amazon.amazonvideo.livingroom\x00")},
		"9012/status":  {Data: []byte("VmRSS:\t110000 kB\n")},
	}
}

// SimFake devolve um Fake com respostas de dumpsys plausiveis.
func SimFake() *Fake {
	return &Fake{Outputs: map[string][]byte{
		"dumpsys window": []byte("  mCurrentFocus=Window{13d203f u0 io.github.aedev.flow/io.github.aedev.flow.MainActivity}\n"),
		"dumpsys media_session": []byte("    package=io.github.aedev.flow\n      state=PlaybackState {state=3, position=1}\n      metadata: size=3, description=Pôr do sol na praia, Canal, null\n"),
		"cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.LEANBACK_LAUNCHER io.github.aedev.flow": []byte("priority=0\nio.github.aedev.flow/.MainActivity\n"),
		"dumpsys power": []byte("  mWakefulness=Awake\n"),
		"pm list packages -3": []byte("package:org.fdroid.fdroid\npackage:io.github.aedev.flow\npackage:com.amazon.amazonvideo.livingroom\npackage:io.hy300.painel\n"),
		"pm install":          []byte("Success\n"),
		"pm install-create":   []byte("Success: created install session [77]\n"),
		"getprop ro.product.cpu.abilist": []byte("armeabi-v7a,armeabi\n"),
		"getprop ro.sf.lcd_density":      []byte("240\n"),
		"pm list packages -d": []byte("package:com.android.toofifi\n"),
		"pm list packages":    []byte("package:com.adups.fota\npackage:com.android.fungo\npackage:com.android.toofifi\npackage:com.xintu.systemadplayer\npackage:com.google.android.gms\npackage:com.google.android.gsf\npackage:io.github.aedev.flow\n"),
	}}
}

// SimScreencap gera um "print" cru 1024x600 que troca de cena a cada 20 s.
func SimScreencap(now time.Time) []byte {
	const w, h = 1024, 600
	scenes := [][2][3]byte{
		{{59, 29, 94}, {240, 112, 58}},  // por do sol
		{{127, 211, 232}, {10, 61, 98}}, // oceano
		{{22, 54, 31}, {79, 154, 74}},   // floresta
	}
	sc := scenes[(now.Unix()/20)%int64(len(scenes))]
	b := make([]byte, 16+w*h*4)
	binary.LittleEndian.PutUint32(b[0:], w)
	binary.LittleEndian.PutUint32(b[4:], h)
	binary.LittleEndian.PutUint32(b[8:], 1)
	for y := 0; y < h; y++ {
		t := float64(y) / h
		var c [3]byte
		for k := 0; k < 3; k++ {
			c[k] = byte(float64(sc[0][k])*(1-t) + float64(sc[1][k])*t)
		}
		for x := 0; x < w; x++ {
			i := 16 + (y*w+x)*4
			b[i], b[i+1], b[i+2], b[i+3] = c[0], c[1], c[2], 255
		}
	}
	return b
}

// SimApps imita o APK exportando a lista de apps (com icones coloridos) no modo simulado.
func SimApps(_ context.Context, name string, args ...string) ([]byte, error) {
	if name != "cat" || len(args) == 0 {
		return nil, nil
	}
	f := args[0]
	if strings.HasSuffix(f, "/apps.json") {
		return []byte(fmt.Sprintf(`{"generated":%d,"apps":[`+
			`{"package":"io.github.aedev.flow","label":"Flow"},`+
			`{"package":"com.amazon.amazonvideo.livingroom","label":"Prime Video"},`+
			`{"package":"org.fdroid.fdroid","label":"F-Droid"},`+
			`{"package":"com.spocky.projengmenu","label":"Projectivy Launcher"}]}`, time.Now().UnixMilli())), nil
	}
	if strings.HasSuffix(f, ".png") {
		img := image.NewRGBA(image.Rect(0, 0, 48, 48))
		h := byte(len(f) * 37)
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = h, 120, 255-h, 255
		}
		var b bytes.Buffer
		_ = png.Encode(&b, img)
		return b.Bytes(), nil
	}
	return nil, nil
}
