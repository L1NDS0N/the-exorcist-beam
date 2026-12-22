//go:build linux

package input

import (
	"encoding/binary"
	"io"
	"os"
	"sync"
	"syscall"
	"time"
)

const (
	uiSetEvBit  = 0x40045564 // _IOW('U', 100, int)
	uiSetKeyBit = 0x40045565 // _IOW('U', 101, int)
	uiDevCreate = 0x5501     // _IO('U', 1)
)

// Uinput e um teclado virtual criado no kernel. Teclas chegam ao Android em
// microssegundos, sem iniciar a JVM como o comando `input`.
type Uinput struct {
	mu sync.Mutex
	f  *os.File
}

// OpenUinput cria o teclado virtual "hy300d" com todas as teclas de Keys.
func OpenUinput() (*Uinput, error) {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if err := ioctl(f, uiSetEvBit, evKey); err != nil {
		f.Close()
		return nil, err
	}
	for _, k := range Keys {
		if k.Linux == 0 { // vai so por `input keyevent`
			continue
		}
		if err := ioctl(f, uiSetKeyBit, uintptr(k.Linux)); err != nil {
			f.Close()
			return nil, err
		}
	}
	if _, err := f.Write(userDev("hy300d")); err != nil {
		f.Close()
		return nil, err
	}
	if err := ioctl(f, uiDevCreate, 0); err != nil {
		f.Close()
		return nil, err
	}
	time.Sleep(200 * time.Millisecond) // o Android leva um instante para registrar o dispositivo
	return &Uinput{f: f}, nil
}

// Tap pressiona e solta a tecla.
func (u *Uinput) Tap(code uint16) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	buf := append(event(evKey, code, 1), event(evSyn, 0, 0)...)
	buf = append(buf, event(evKey, code, 0)...)
	buf = append(buf, event(evSyn, 0, 0)...)
	_, err := u.f.Write(buf)
	return err
}

func ioctl(f *os.File, req, arg uintptr) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, arg); e != 0 {
		return e
	}
	return nil
}

// userDev monta struct uinput_user_dev (1116 bytes). Vendor/product
// genericos fazem o Android usar o Generic.kl.
func userDev(name string) []byte {
	b := make([]byte, 80+8+4+4*64*4)
	copy(b[:79], name)
	binary.LittleEndian.PutUint16(b[80:], 0x06)   // BUS_VIRTUAL
	binary.LittleEndian.PutUint16(b[82:], 0x1209) // vendor
	binary.LittleEndian.PutUint16(b[84:], 0x3300) // product
	binary.LittleEndian.PutUint16(b[86:], 1)      // version
	return b
}

const uiSetRelBit = 0x40045566 // _IOW('U', 102, int)

// OpenMouse cria o mouse virtual "hy300d-mouse" (REL X/Y/roda + botoes).
// O Android mostra a seta propria enquanto ele existe; Close o remove.
func OpenMouse() (io.WriteCloser, error) {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	steps := [][2]uintptr{{uiSetEvBit, evKey}, {uiSetEvBit, evRel},
		{uiSetKeyBit, btnLeft}, {uiSetKeyBit, btnRight}, {uiSetKeyBit, btnMiddle},
		{uiSetRelBit, relX}, {uiSetRelBit, relY}, {uiSetRelBit, relWheel}}
	for _, s := range steps {
		if err := ioctl(f, s[0], s[1]); err != nil {
			f.Close()
			return nil, err
		}
	}
	if _, err := f.Write(userDev("hy300d-mouse")); err != nil {
		f.Close()
		return nil, err
	}
	if err := ioctl(f, uiDevCreate, 0); err != nil {
		f.Close()
		return nil, err
	}
	time.Sleep(200 * time.Millisecond)
	return f, nil // fechar o fd destroi o dispositivo
}
