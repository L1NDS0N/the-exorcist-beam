//go:build !linux

package update

import "errors"

func Swap(string, string, int, []string) error { return errors.New("só no projetor") }

func Up(string) error { return nil }
