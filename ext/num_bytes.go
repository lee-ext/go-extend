package ext

import (
	"fmt"
	"slices"
	"unsafe"
)

func NumberToBytes[T Number](t T) []byte {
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

func BytesToNumber[T Number](bytes []byte) T {
	size := int(unsafe.Sizeof(*new(T)))
	if len(bytes) < size {
		return T(0)
	}
	return BytesCastNumberLe[T](bytes)
}

func NumbersToBytes[T Number](numbers Vec[T]) []byte {
	size := int(unsafe.Sizeof(*new(T)))
	numbers = numbers.Clone()
	bytes := UnsafeCast[[]byte](numbers)
	ptr := (*[3]int)(unsafe.Pointer(&bytes))
	ptr[1], ptr[2] = ptr[1]*size, ptr[2]*size
	return bytes
}

func BytesToNumbers[T Number](bytes []byte) Vec[T] {
	size := int(unsafe.Sizeof(*new(T)))
	if len(bytes)%size > 0 {
		panic(fmt.Errorf("bad bytes len: %v", len(bytes)))
	}
	bytes = slices.Clone(bytes)
	numbers := UnsafeCast[Vec[T]](bytes)
	ptr := (*[3]int)(unsafe.Pointer(&numbers))
	ptr[1], ptr[2] = ptr[1]/size, ptr[2]/size
	return numbers
}
