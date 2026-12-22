//go:build !linux

package input

import (
	"errors"
	"io"
)

// Uinput so existe em Linux/Android.
type Uinput struct{}

func OpenUinput() (*Uinput, error) { return nil, errors.New("uinput indisponivel neste sistema") }
func (*Uinput) Tap(uint16) error   { return errors.New("uinput indisponivel") }

// OpenMouse so existe em Linux/Android.
func OpenMouse() (io.WriteCloser, error) { return nil, errors.New("uinput indisponivel neste sistema") }
