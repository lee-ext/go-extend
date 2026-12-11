package ext

import "encoding/binary"

var (
	_BE = binary.BigEndian
	_LE = binary.LittleEndian
)

// Bytes is a mutable byte slice with endian-aware accessors.
// Concurrent use is unsafe.
type Bytes Vec[byte]

// Bytes_ allocates a zero-filled byte slice of length bytes.
func Bytes_(length int) Bytes {
	return make([]byte, length)
}

// Len returns the number of elements.
func (b Bytes) Len() int {
	return len(b)
}

// Empty reports whether the container has no elements.
func (b Bytes) Empty() bool {
	return len(b) == 0
}

// Cap returns the storage capacity.
func (b Bytes) Cap() int {
	return cap(b)
}

// ForEach calls fn for each element.
func (b Bytes) ForEach(fn func(byte)) {
	for _, e := range b {
		fn(e)
	}
}

// ForEachWhile calls fn until it returns false or traversal ends.
func (b Bytes) ForEachWhile(fn func(byte) bool) {
	for _, e := range b {
		if !fn(e) {
			return
		}
	}
}

// ReadBytes returns a mutable view of b with capacity limited to length.
// It panics if the range is outside b. Synchronize concurrent access to shared bytes.
func (b Bytes) ReadBytes(offset, length int) Bytes {
	b = b[:len(b):len(b)]
	end := offset + length
	return b[offset:end:end]
}

// ReadString returns a copied string when copyData is true; otherwise it borrows b, which must
// remain unchanged for the string lifetime.
func (b Bytes) ReadString(offset, length int, copyData bool) string {
	bytes := b.ReadBytes(offset, length)
	if copyData {
		return string(bytes)
	}
	return BytesCastStr(bytes)
}

// WriteBytes copies bytes into b at offset and panics if the range is outside b.
func (b Bytes) WriteBytes(offset int, bytes Bytes) {
	copy(b.ReadBytes(offset, len(bytes)), bytes)
}

// WriteString copies str into b at offset and panics if the range is outside b.
func (b Bytes) WriteString(offset int, str string) {
	copy(b.ReadBytes(offset, len(str)), str)
}

// ReadInt8 reads a single-byte value at offset.
func (b Bytes) ReadInt8(offset int) int8 {
	return UnsafeCast[int8](b[offset])
}

// ReadInt16 reads a big-endian value at offset.
func (b Bytes) ReadInt16(offset int) int16 {
	return UnsafeCast[int16](_BE.Uint16(b[offset:]))
}

// ReadInt32 reads a big-endian value at offset.
func (b Bytes) ReadInt32(offset int) int32 {
	return UnsafeCast[int32](_BE.Uint32(b[offset:]))
}

// ReadInt64 reads a big-endian value at offset.
func (b Bytes) ReadInt64(offset int) int64 {
	return UnsafeCast[int64](_BE.Uint64(b[offset:]))
}

// ReadUInt8 reads a single-byte value at offset.
func (b Bytes) ReadUInt8(offset int) uint8 {
	return b[offset]
}

// ReadUInt16 reads a big-endian value at offset.
func (b Bytes) ReadUInt16(offset int) uint16 {
	return _BE.Uint16(b[offset:])
}

// ReadUInt32 reads a big-endian value at offset.
func (b Bytes) ReadUInt32(offset int) uint32 {
	return _BE.Uint32(b[offset:])
}

// ReadUInt64 reads a big-endian value at offset.
func (b Bytes) ReadUInt64(offset int) uint64 {
	return _BE.Uint64(b[offset:])
}

// ReadFloat32 reads a big-endian value at offset.
func (b Bytes) ReadFloat32(offset int) float32 {
	return UnsafeCast[float32](_BE.Uint32(b[offset:]))
}

// ReadFloat64 reads a big-endian value at offset.
func (b Bytes) ReadFloat64(offset int) float64 {
	return UnsafeCast[float64](_BE.Uint64(b[offset:]))
}

// WriteInt8 writes a single-byte value at offset.
func (b Bytes) WriteInt8(offset int, value int8) {
	b[offset] = UnsafeCast[uint8](value)
}

// WriteInt16 writes a big-endian value at offset.
func (b Bytes) WriteInt16(offset int, value int16) {
	_BE.PutUint16(b[offset:], UnsafeCast[uint16](value))
}

// WriteInt32 writes a big-endian value at offset.
func (b Bytes) WriteInt32(offset int, value int32) {
	_BE.PutUint32(b[offset:], UnsafeCast[uint32](value))
}

// WriteInt64 writes a big-endian value at offset.
func (b Bytes) WriteInt64(offset int, value int64) {
	_BE.PutUint64(b[offset:], UnsafeCast[uint64](value))
}

// WriteUInt8 writes a single-byte value at offset.
func (b Bytes) WriteUInt8(offset int, value uint8) {
	b[offset] = value
}

// WriteUInt16 writes a big-endian value at offset.
func (b Bytes) WriteUInt16(offset int, value uint16) {
	_BE.PutUint16(b[offset:], value)
}

// WriteUInt32 writes a big-endian value at offset.
func (b Bytes) WriteUInt32(offset int, value uint32) {
	_BE.PutUint32(b[offset:], value)
}

// WriteUInt64 writes a big-endian value at offset.
func (b Bytes) WriteUInt64(offset int, value uint64) {
	_BE.PutUint64(b[offset:], value)
}

// WriteFloat32 writes a big-endian value at offset.
func (b Bytes) WriteFloat32(offset int, value float32) {
	_BE.PutUint32(b[offset:], UnsafeCast[uint32](value))
}

// WriteFloat64 writes a big-endian value at offset.
func (b Bytes) WriteFloat64(offset int, value float64) {
	_BE.PutUint64(b[offset:], UnsafeCast[uint64](value))
}

// ReadInt16Le reads a little-endian value at offset.
func (b Bytes) ReadInt16Le(offset int) int16 {
	return UnsafeCast[int16](_LE.Uint16(b[offset:]))
}

// ReadInt32Le reads a little-endian value at offset.
func (b Bytes) ReadInt32Le(offset int) int32 {
	return UnsafeCast[int32](_LE.Uint32(b[offset:]))
}

// ReadInt64Le reads a little-endian value at offset.
func (b Bytes) ReadInt64Le(offset int) int64 {
	return UnsafeCast[int64](_LE.Uint64(b[offset:]))
}

// ReadUInt16Le reads a little-endian value at offset.
func (b Bytes) ReadUInt16Le(offset int) uint16 {
	return _LE.Uint16(b[offset:])
}

// ReadUInt32Le reads a little-endian value at offset.
func (b Bytes) ReadUInt32Le(offset int) uint32 {
	return _LE.Uint32(b[offset:])
}

// ReadUInt64Le reads a little-endian value at offset.
func (b Bytes) ReadUInt64Le(offset int) uint64 {
	return _LE.Uint64(b[offset:])
}

// ReadFloat32Le reads a little-endian value at offset.
func (b Bytes) ReadFloat32Le(offset int) float32 {
	return UnsafeCast[float32](_LE.Uint32(b[offset:]))
}

// ReadFloat64Le reads a little-endian value at offset.
func (b Bytes) ReadFloat64Le(offset int) float64 {
	return UnsafeCast[float64](_LE.Uint64(b[offset:]))
}

// WriteInt16Le writes a little-endian value at offset.
func (b Bytes) WriteInt16Le(offset int, value int16) {
	_LE.PutUint16(b[offset:], UnsafeCast[uint16](value))
}

// WriteInt32Le writes a little-endian value at offset.
func (b Bytes) WriteInt32Le(offset int, value int32) {
	_LE.PutUint32(b[offset:], UnsafeCast[uint32](value))
}

// WriteInt64Le writes a little-endian value at offset.
func (b Bytes) WriteInt64Le(offset int, value int64) {
	_LE.PutUint64(b[offset:], UnsafeCast[uint64](value))
}

// WriteUInt16Le writes a little-endian value at offset.
func (b Bytes) WriteUInt16Le(offset int, value uint16) {
	_LE.PutUint16(b[offset:], value)
}

// WriteUInt32Le writes a little-endian value at offset.
func (b Bytes) WriteUInt32Le(offset int, value uint32) {
	_LE.PutUint32(b[offset:], value)
}

// WriteUInt64Le writes a little-endian value at offset.
func (b Bytes) WriteUInt64Le(offset int, value uint64) {
	_LE.PutUint64(b[offset:], value)
}

// WriteFloat32Le writes a little-endian value at offset.
func (b Bytes) WriteFloat32Le(offset int, value float32) {
	_LE.PutUint32(b[offset:], UnsafeCast[uint32](value))
}

// WriteFloat64Le writes a little-endian value at offset.
func (b Bytes) WriteFloat64Le(offset int, value float64) {
	_LE.PutUint64(b[offset:], UnsafeCast[uint64](value))
}
