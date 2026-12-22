package input

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
)

// ErrUnknownKey indica nome de tecla fora de Keys.
var ErrUnknownKey = errors.New("tecla desconhecida")

// KeyDevice envia um toque de tecla (pressiona e solta) por codigo Linux.
type KeyDevice interface {
	Tap(code uint16) error
}

// Injector usa o teclado virtual (uinput) quando disponivel; senao, `input keyevent`.
type Injector struct {
	Dev    KeyDevice // pode ser nil
	Runner device.Runner
}

// Key envia a tecla pelo nome.
func (in *Injector) Key(ctx context.Context, name string) error {
	k, ok := Keys[name]
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownKey, name)
	}
	if in.Dev != nil && k.Linux != 0 {
		if err := in.Dev.Tap(k.Linux); err == nil {
			return nil
		}
	}
	_, err := in.Runner.Run(ctx, "input", "keyevent", strconv.Itoa(k.Android))
	return err
}

// Text digita texto no campo focado.
func (in *Injector) Text(ctx context.Context, s string) error {
	if s == "" {
		return nil
	}
	_, err := in.Runner.Run(ctx, "input", "text", EscapeText(s))
	return err
}
