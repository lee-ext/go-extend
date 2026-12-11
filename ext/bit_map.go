package ext

import "unsafe"

// BitMap stores bits in an integer, indexed from the least significant bit.
// Concurrent use is unsafe.
type BitMap[T Integer] struct {
	value T
}

// BitMap_ constructs a BitMap value.
func BitMap_[T Integer](value T) BitMap[T] {
	return BitMap[T]{value}
}

// Value returns the underlying value.
func (bm *BitMap[T]) Value() T {
	return bm.value
}

// Set updates the indexed value.
func (bm *BitMap[T]) Set(index int, b bool) {
	v := bm.value
	if b {
		v |= T(1) << index
	} else {
		v &= ^(T(1) << index)
	}
	bm.value = v
}

// Get returns the indexed bit, or false beyond the integer width.
func (bm *BitMap[T]) Get(index int) bool {
	if index >= int(unsafe.Sizeof(bm.value))*8 {
		return false
	}
	return bm.get(index)
}

// Count returns the number of set bits.
func (bm *BitMap[T]) Count() int {
	count := 0
	length := int(unsafe.Sizeof(bm.value)) * 8
	for i := range length {
		if bm.get(i) {
			count += 1
		}
	}
	return count
}

func (bm *BitMap[T]) get(index int) bool {
	return (bm.value>>index)&1 == 1
}

// BytesBitMap stores bits in a growable byte slice, least significant bit first.
// Concurrent use is unsafe.
type BytesBitMap struct {
	value []byte
}

// BytesBitMap_ wraps value without copying; mutations share storage until growth.
// Callers must coordinate concurrent access to the shared buffer.
func BytesBitMap_(value []byte) BytesBitMap {
	return BytesBitMap{value}
}

// Value returns the shared mutable bytes; growth may detach them. Synchronize access while
// storage is shared.
func (bm *BytesBitMap) Value() []byte {
	return bm.value
}

// Set updates the indexed value.
func (bm *BytesBitMap) Set(index int, b bool) {
	outIndex := index / 8
	if outIndex >= len(bm.value) {
		value := make([]byte, outIndex+1)
		copy(value, bm.value)
		bm.value = value
	}
	v := bm.value[outIndex]
	inIndex := index % 8
	if b {
		v |= byte(1) << inIndex
	} else {
		v &= ^(byte(1) << inIndex)
	}
	bm.value[outIndex] = v
}

// Get returns the indexed bit, or false beyond the current storage.
func (bm *BytesBitMap) Get(index int) bool {
	if index >= len(bm.value)*8 {
		return false
	}
	return bm.get(index)
}

// Count returns the number of set bits.
func (bm *BytesBitMap) Count() int {
	count := 0
	length := len(bm.value) * 8
	for i := range length {
		if bm.get(i) {
			count += 1
		}
	}
	return count
}

// Len returns the number of bits in the backing slice.
func (bm *BytesBitMap) Len() int {
	return len(bm.value) * 8
}

func (bm *BytesBitMap) get(index int) bool {
	return (bm.value[index/8]>>(index%8))&1 == 1
}

// Bytes2BitMap stores two-bit values in a growable byte slice.
// Concurrent use is unsafe.
type Bytes2BitMap struct {
	bm BytesBitMap
}

// Bytes2BitMap_ wraps value without copying; mutations share storage until growth.
// Callers must coordinate concurrent access to the shared buffer.
func Bytes2BitMap_(value []byte) Bytes2BitMap {
	return Bytes2BitMap{BytesBitMap{value}}
}

// Value returns the shared mutable bytes; growth may detach them. Synchronize access while
// storage is shared.
func (bm *Bytes2BitMap) Value() []byte {
	return bm.bm.value
}

// Set stores a two-bit value, ignoring values greater than three.
func (bm *Bytes2BitMap) Set(index int, v uint8) {
	if v < 1<<2 {
		index *= 2
		for i := range 2 {
			bm.bm.Set(index+i, (v>>i)&1 == 1)
		}
	}
}

// Get returns the indexed value, or zero beyond the current storage.
func (bm *Bytes2BitMap) Get(index int) uint8 {
	v := 0
	index *= 2
	for i := range 2 {
		if bm.bm.Get(index + i) {
			v += 1 << i
		}
	}
	return uint8(v)
}

// Len returns the number of elements.
func (bm *Bytes2BitMap) Len() int {
	return bm.bm.Len() / 2
}
