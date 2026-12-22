package input

import (
	"encoding/binary"
	"unsafe"
)

const (
	evSyn = 0x00
	evKey = 0x01
)

// event monta um struct input_event. O timeval tem o tamanho de long
// (4 bytes em ARMv7 32-bit, 8 em 64-bit); o kernel preenche o horario.
func event(typ, code uint16, value int32) []byte {
	tv := int(unsafe.Sizeof(uintptr(0))) * 2
	b := make([]byte, tv+8)
	binary.LittleEndian.PutUint16(b[tv:], typ)
	binary.LittleEndian.PutUint16(b[tv+2:], code)
	binary.LittleEndian.PutUint32(b[tv+4:], uint32(value))
	return b
}
