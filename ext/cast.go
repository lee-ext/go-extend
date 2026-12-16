package ext

import (
	"errors"
	"unsafe"
)

var (
	_UnsafeCastSizeErr  = errors.New("UnsafeCast: source and destination sizes differ")
	_UnsafeCastAlignErr = errors.New("UnsafeCast: destination alignment exceeds source alignment")
)

// UnsafeCast reinterprets a value as another type of the same size.
// Callers must ensure compatible memory layout and pointer semantics.
// It panics if source and destination sizes differ or if R requires stricter alignment than T.
func UnsafeCast[R, T any](t T) (r R) {
	if unsafe.Sizeof(r) != unsafe.Sizeof(t) {
		panic(_UnsafeCastSizeErr)
	}
	if unsafe.Alignof(r) > unsafe.Alignof(t) {
		panic(_UnsafeCastAlignErr)
	}
	r = *(*R)(unsafe.Pointer(&t))
	return
}

// BytesCastStr returns a string borrowing bytes. Keep the buffer unchanged and unreused for the
// string lifetime; synchronize concurrent access.
func BytesCastStr(bytes Bytes) string {
	return unsafe.String(unsafe.SliceData(bytes), len(bytes))
}

// StrCastBytes returns a read-only view of str. Keep it read-only for its entire lifetime,
// including concurrent access.
func StrCastBytes(str string) Bytes {
	return unsafe.Slice(unsafe.StringData(str), len(str))
}

// BytesCastNumber decodes a big-endian number and panics if bytes is too short.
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

// BytesCastNumberLe decodes a little-endian number and panics if bytes is too short.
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
