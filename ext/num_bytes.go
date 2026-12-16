package ext

import (
	"errors"
	"fmt"
	"unsafe"
)

var _BytesLenErr = errors.New("bytes: length is not a multiple of the element size")

// NumberToBytes returns a new big-endian byte slice encoding t.
func NumberToBytes[T Number](t T) []byte {
	size := int(unsafe.Sizeof(t))
	bytes := make([]byte, size)
	switch size {
	case 1:
		bytes[0] = UnsafeCast[uint8](t)
	case 2:
		_BE.PutUint16(bytes, UnsafeCast[uint16](t))
	case 4:
		_BE.PutUint32(bytes, UnsafeCast[uint32](t))
	case 8:
		_BE.PutUint64(bytes, UnsafeCast[uint64](t))
	}
	return bytes
}

// NumberToBytesLe returns a new little-endian byte slice encoding t.
func NumberToBytesLe[T Number](t T) []byte {
	size := int(unsafe.Sizeof(t))
	bytes := make([]byte, size)
	switch size {
	case 1:
		bytes[0] = UnsafeCast[uint8](t)
	case 2:
		_LE.PutUint16(bytes, UnsafeCast[uint16](t))
	case 4:
		_LE.PutUint32(bytes, UnsafeCast[uint32](t))
	case 8:
		_LE.PutUint64(bytes, UnsafeCast[uint64](t))
	}
	return bytes
}

// BytesToNumber decodes a big-endian number, returning zero if bytes is too short.
func BytesToNumber[T Number](bytes []byte) T {
	size := int(unsafe.Sizeof(*new(T)))
	if len(bytes) < size {
		return T(0)
	}
	return BytesCastNumber[T](bytes)
}

// BytesToNumberLe decodes a little-endian number, returning zero if bytes is too short.
func BytesToNumberLe[T Number](bytes []byte) T {
	size := int(unsafe.Sizeof(*new(T)))
	if len(bytes) < size {
		return T(0)
	}
	return BytesCastNumberLe[T](bytes)
}

// NumbersToBytes returns an independent byte copy of the numbers in native byte order.
func NumbersToBytes[T Number](numbers Vec[T]) []byte {
	if numbers == nil {
		return nil
	}
	if len(numbers) == 0 {
		return []byte{}
	}
	size := int(unsafe.Sizeof(*new(T)))
	byteLen := len(numbers) * size
	bytes := make([]byte, byteLen)
	src := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(numbers))), byteLen)
	copy(bytes, src)
	return bytes
}

// BytesToNumbers returns an independent numeric copy in native byte order; byte length must be
// a multiple of the element size.
func BytesToNumbers[T Number](bytes []byte) Vec[T] {
	size := int(unsafe.Sizeof(*new(T)))
	if len(bytes)%size != 0 {
		panic(fmt.Errorf("%w: %d", _BytesLenErr, len(bytes)))
	}
	if bytes == nil {
		return nil
	}
	if len(bytes) == 0 {
		return Vec[T]{}
	}
	numbers := make(Vec[T], len(bytes)/size)
	dst := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(numbers))), len(bytes))
	copy(dst, bytes)
	return numbers
}
