package ext

import (
	"errors"
	"math/bits"
	"slices"
	"unsafe"
)

var _BitMapIndexErr = errors.New("bitmap: negative index")

// BitMap stores bits in an integer, indexed from the least significant bit.
// Concurrent use is unsafe.
type BitMap[T Integer] struct {
	value T
}

// BitMap_ constructs a BitMap initialized with value.
func BitMap_[T Integer](value T) BitMap[T] {
	return BitMap[T]{value}
}

// Value returns the underlying value.
func (bm *BitMap[T]) Value() T {
	return bm.value
}

// Set updates the indexed bit; it panics if index is negative.
func (bm *BitMap[T]) Set(index int, b bool) {
	if index < 0 {
		panic(_BitMapIndexErr)
	}
	v := bm.value
	if b {
		v |= T(1) << index
	} else {
		v &= ^(T(1) << index)
	}
	bm.value = v
}

// Get returns the indexed bit, or false if index is out of range.
func (bm *BitMap[T]) Get(index int) bool {
	if index < 0 || index >= int(unsafe.Sizeof(bm.value))*8 {
		return false
	}
	return bm.get(index)
}

// Count returns the number of set bits.
func (bm *BitMap[T]) Count() int {
	switch unsafe.Sizeof(bm.value) {
	case 1:
		return bits.OnesCount8(uint8(bm.value))
	case 2:
		return bits.OnesCount16(uint16(bm.value))
	case 4:
		return bits.OnesCount32(uint32(bm.value))
	default:
		return bits.OnesCount64(uint64(bm.value))
	}
}

func (bm *BitMap[T]) get(index int) bool {
	return (bm.value>>index)&1 == 1
}

// BytesBitMap stores bits in a growable byte slice, least significant bit first.
// Copies share the backing array until reallocation.
// Concurrent use is unsafe.
type BytesBitMap struct {
	value []byte
}

// BytesBitMap_ wraps the current length of value without copying.
// Callers must coordinate concurrent access to the shared buffer.
func BytesBitMap_(value []byte) BytesBitMap {
	return BytesBitMap{slices.Clip(value)}
}

// Value returns a mutable view with capacity limited to its length.
// Reallocation detaches the view. Synchronize access while storage is shared.
func (bm *BytesBitMap) Value() []byte {
	return slices.Clip(bm.value)
}

// Set updates the indexed bit, growing the bitmap if necessary.
// It panics if index is negative.
func (bm *BytesBitMap) Set(index int, b bool) {
	if index < 0 {
		panic(_BitMapIndexErr)
	}
	outIndex := index / 8
	bm.grow(outIndex + 1)
	v := bm.value[outIndex]
	inIndex := index % 8
	if b {
		v |= byte(1) << inIndex
	} else {
		v &= ^(byte(1) << inIndex)
	}
	bm.value[outIndex] = v
}

// Get returns the indexed bit, or false if index is out of range.
func (bm *BytesBitMap) Get(index int) bool {
	if index < 0 || index/8 >= len(bm.value) {
		return false
	}
	return bm.get(index)
}

// Count returns the number of set bits.
func (bm *BytesBitMap) Count() int {
	count := 0
	for _, b := range bm.value {
		count += bits.OnesCount8(b)
	}
	return count
}

// Len returns the number of bits in the backing slice.
func (bm *BytesBitMap) Len() int {
	return len(bm.value) * 8
}

func (bm *BytesBitMap) grow(length int) {
	if oldLen := len(bm.value); length > oldLen {
		bm.value = slices.Grow(bm.value, length-oldLen)[:length]
		clear(bm.value[oldLen:])
	}
}

func (bm *BytesBitMap) get(index int) bool {
	return (bm.value[index/8]>>(index%8))&1 == 1
}

// Bytes2BitMap stores two-bit values in a growable byte slice.
// Copies share the backing array until reallocation.
// Concurrent use is unsafe.
type Bytes2BitMap struct {
	bm BytesBitMap
}

// Bytes2BitMap_ wraps the current length of value without copying.
// Callers must coordinate concurrent access to the shared buffer.
func Bytes2BitMap_(value []byte) Bytes2BitMap {
	return Bytes2BitMap{BytesBitMap_(value)}
}

// Value returns a mutable view with capacity limited to its length.
// Reallocation detaches the view. Synchronize access while storage is shared.
func (bm *Bytes2BitMap) Value() []byte {
	return bm.bm.Value()
}

// Set stores a two-bit value, ignoring values greater than three.
// It panics if index is negative and the value fits in two bits.
func (bm *Bytes2BitMap) Set(index int, v uint8) {
	if v >= 4 {
		return
	}
	if index < 0 {
		panic(_BitMapIndexErr)
	}
	byteIndex := index / 4
	bm.bm.grow(byteIndex + 1)
	shift := (index % 4) * 2
	mask := byte(3) << shift
	bm.bm.value[byteIndex] = bm.bm.value[byteIndex]&^mask | v<<shift
}

// Get returns the indexed value, or zero if index is out of range.
func (bm *Bytes2BitMap) Get(index int) uint8 {
	byteIndex := index / 4
	if index < 0 || byteIndex >= len(bm.bm.value) {
		return 0
	}
	return (bm.bm.value[byteIndex] >> ((index % 4) * 2)) & 3
}

// Len returns the number of two-bit slots in the backing slice.
func (bm *Bytes2BitMap) Len() int {
	return len(bm.bm.value) * 4
}
