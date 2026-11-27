package ext

import (
	"unsafe"
)

// UnsafeCast reinterprets a value as another type of the same size.
// Callers must ensure compatible alignment, memory layout, and pointer semantics.
func UnsafeCast[R, T any](t T) (r R) {
	if unsafe.Sizeof(r) != unsafe.Sizeof(t) {
		panic("UnsafeCast: source and destination sizes differ")
	}
	r = *(*R)(unsafe.Pointer(&t))
	return
}

// BytesCastStr Avoid unsafe conversions that cause memory copies.
func BytesCastStr(bytes Bytes) string {
	return unsafe.String(unsafe.SliceData(bytes), len(bytes))
}

// StrCastBytes returns a byte slice sharing the string's memory without copying.
// The returned slice must not be modified.
func StrCastBytes(str string) Bytes {
	return unsafe.Slice(unsafe.StringData(str), len(str))
}

// BytesCastNumber Big-endian conversion
func BytesCastNumber[T Number](bytes []byte) T {
	t := *new(T)
	size := unsafe.Sizeof(t)
	switch size {
	case 1:
		t = UnsafeCast[T](bytes[0])
	case 2:
		t = UnsafeCast[T](_BE.Uint16(bytes))
	case 4:
		t = UnsafeCast[T](_BE.Uint32(bytes))
	case 8:
		t = UnsafeCast[T](_BE.Uint64(bytes))
	}
	return t
}

// BytesCastNumberLe Little-endian conversion
func BytesCastNumberLe[T Number](bytes []byte) T {
	t := *new(T)
	size := unsafe.Sizeof(t)
	switch size {
	case 1:
		t = UnsafeCast[T](bytes[0])
	case 2:
		t = UnsafeCast[T](_LE.Uint16(bytes))
	case 4:
		t = UnsafeCast[T](_LE.Uint32(bytes))
	case 8:
		t = UnsafeCast[T](_LE.Uint64(bytes))
	}
	return t
}
