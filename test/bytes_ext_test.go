package test

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	. "github.com/lee-ext/go-extend/ext"
)

func TestBytesNumbers(t *testing.T) {
	b := Bytes_(64)
	b.WriteInt32(0, -520)
	if b.ReadInt32(0) != -520 || b.ReadUInt32(0) != uint32(0xfffffdf8) {
		t.Errorf("Int32 = %d/%d", b.ReadInt32(0), b.ReadUInt32(0))
	}
	b.WriteInt64(8, math.MinInt64)
	if b.ReadInt64(8) != math.MinInt64 {
		t.Errorf("Int64 = %d", b.ReadInt64(8))
	}
	b.WriteInt8(16, -7)
	if b.ReadInt8(16) != -7 || b.ReadUInt8(16) != 249 {
		t.Errorf("Int8 = %d/%d", b.ReadInt8(16), b.ReadUInt8(16))
	}
	b.WriteInt16(17, -300)
	if b.ReadInt16(17) != -300 {
		t.Errorf("Int16 = %d", b.ReadInt16(17))
	}
	b.WriteFloat32(19, 1.5)
	if b.ReadFloat32(19) != 1.5 {
		t.Errorf("Float32 = %v", b.ReadFloat32(19))
	}
	b.WriteFloat64(23, 2.25)
	if b.ReadFloat64(23) != 2.25 {
		t.Errorf("Float64 = %v", b.ReadFloat64(23))
	}
	b.WriteUInt16(31, 65535)
	b.WriteUInt64(33, math.MaxUint64)
	if b.ReadUInt16(31) != 65535 || b.ReadUInt64(33) != math.MaxUint64 {
		t.Errorf("UInt = %d/%d", b.ReadUInt16(31), b.ReadUInt64(33))
	}
}

func TestBytesNumbersLE(t *testing.T) {
	b := Bytes_(64)
	b.WriteInt16Le(0, -300)
	b.WriteInt32Le(2, -520)
	b.WriteInt64Le(6, math.MinInt64)
	b.WriteUInt16Le(14, 65535)
	b.WriteUInt32Le(16, math.MaxUint32)
	b.WriteUInt64Le(20, math.MaxUint64)
	b.WriteFloat32Le(28, 1.5)
	b.WriteFloat64Le(32, 2.25)
	if b.ReadInt16Le(0) != -300 || b.ReadInt32Le(2) != -520 || b.ReadInt64Le(6) != math.MinInt64 {
		t.Errorf("LE ints = %d/%d/%d", b.ReadInt16Le(0), b.ReadInt32Le(2), b.ReadInt64Le(6))
	}
	if b.ReadUInt16Le(14) != 65535 || b.ReadUInt32Le(16) != math.MaxUint32 || b.ReadUInt64Le(20) != math.MaxUint64 {
		t.Error("LE uints mismatch")
	}
	if b.ReadFloat32Le(28) != 1.5 || b.ReadFloat64Le(32) != 2.25 {
		t.Error("LE floats mismatch")
	}
	// writing big-endian then reading little-endian must differ
	b.WriteInt32(40, 0x01020304)
	if b.ReadInt32(40) == b.ReadInt32Le(40) {
		t.Error("big and little endian reads should not agree")
	}
	if b.ReadInt32Le(40) != 0x04030201 {
		t.Errorf("ReadInt32Le = %#x", b.ReadInt32Le(40))
	}
}

func TestBytesStrAndSlices(t *testing.T) {
	b := Bytes_(32)
	b.WriteString(0, "hello")
	if s := b.ReadString(0, 5, true); s != "hello" {
		t.Errorf("ReadString copy = %q", s)
	}
	if s := b.ReadString(0, 5, false); s != "hello" {
		t.Errorf("ReadString view = %q", s)
	}
	b.WriteBytes(6, Bytes{'w', 'o', 'r', 'l', 'd'})
	if got := b.ReadBytes(6, 5); string(got) != "world" {
		t.Errorf("ReadBytes = %q", got)
	}
	if b.Len() != 32 || b.Empty() || b.Cap() != 32 {
		t.Errorf("meta len=%d cap=%d", b.Len(), b.Cap())
	}
	if Bytes_(0).Empty() != true || Bytes_(0).Len() != 0 {
		t.Error("empty Bytes meta wrong")
	}
	count := 0
	b.ForEach(func(byte) { count++ })
	if count != 32 {
		t.Errorf("ForEach count = %d", count)
	}
	n := 0
	b.ForEachWhile(func(byte) bool { n++; return n < 3 })
	if n != 3 {
		t.Errorf("ForEachWhile n = %d", n)
	}
}

func TestBytesBulkOperationsRespectLength(t *testing.T) {
	parent := Bytes{1, 2, 3, 4}
	b := parent[:2]
	for _, call := range []struct {
		name string
		run  func()
	}{
		{"read bytes", func() { b.ReadBytes(2, 2) }},
		{"read string", func() { b.ReadString(1, 2, false) }},
		{"write bytes", func() { b.WriteBytes(1, Bytes{7, 8}) }},
		{"write string", func() { b.WriteString(1, "AB") }},
	} {
		if !panics(call.run) {
			t.Errorf("%s past length must panic", call.name)
		}
		if !slices.Equal(parent, []byte{1, 2, 3, 4}) {
			t.Fatalf("%s changed parent: %v", call.name, parent)
		}
	}
	view := b.ReadBytes(0, 1)
	if cap(view) != len(view) {
		t.Fatalf("view capacity = %d, want length %d", cap(view), len(view))
	}
	view[0] = 5
	if parent[0] != 5 || b.ReadBytes(len(b), 0).Len() != 0 {
		t.Fatalf("invalid shared or empty view: %v", parent)
	}
}

func TestBitMap(t *testing.T) {
	bm := BitMap_[uint8](0)
	bm.Set(0, true)
	bm.Set(3, true)
	if bm.Value() != 0b1001 || !bm.Get(0) || !bm.Get(3) || bm.Get(1) {
		t.Fatalf("BitMap = %08b", bm.Value())
	}
	if bm.Get(-1) || bm.Get(8) || bm.Get(100) {
		t.Error("out of range Get should be false")
	}
	if !panics(func() { bm.Set(-1, true) }) {
		t.Error("BitMap.Set(-1) should panic")
	}
	if bm.Count() != 2 {
		t.Errorf("Count = %d", bm.Count())
	}
	bm.Set(0, false)
	if bm.Get(0) || bm.Value() != 0b1000 {
		t.Errorf("clear bit = %08b", bm.Value())
	}
	u64 := BitMap_[uint64](0)
	u64.Set(63, true)
	if !u64.Get(63) || u64.Count() != 1 {
		t.Errorf("uint64 bit63 = %d", u64.Count())
	}
	if i8 := BitMap_[int8](-1); i8.Count() != 8 {
		t.Errorf("int8(-1).Count() = %d, want 8", i8.Count())
	}
	if i16 := BitMap_[int16](-1); i16.Count() != 16 {
		t.Errorf("int16(-1).Count() = %d, want 16", i16.Count())
	}
	if i32 := BitMap_[int32](-1); i32.Count() != 32 {
		t.Errorf("int32(-1).Count() = %d, want 32", i32.Count())
	}
	if i64 := BitMap_[int64](-1); i64.Count() != 64 {
		t.Errorf("int64(-1).Count() = %d, want 64", i64.Count())
	}
}

func TestBytesBitMap(t *testing.T) {
	bm := BytesBitMap_(make([]byte, 1))
	bm.Set(0, true)
	bm.Set(9, true)
	if !bm.Get(0) || !bm.Get(9) || bm.Get(1) {
		t.Fatalf("BytesBitMap get = %v", bm.Value())
	}
	// Set(9) grows the backing slice to 2 bytes, so Len() is 16 bits.
	if bm.Count() != 2 || bm.Len() != 16 {
		t.Errorf("Count=%d Len=%d", bm.Count(), bm.Len())
	}
	if bm.Get(100) {
		t.Error("out of range Get should be false")
	}
	// Set beyond capacity grows the backing slice
	big := BytesBitMap_(nil)
	big.Set(40, true)
	if !big.Get(40) || big.Count() != 1 || len(big.Value()) < 6 {
		t.Errorf("grow on Set = %v count=%d", big.Value(), big.Count())
	}
	big.Set(40, false)
	if big.Get(40) || big.Count() != 0 {
		t.Errorf("clear grown bit = %d", big.Count())
	}
}

func TestBytesBitMapBoundsAndBorrowedStorage(t *testing.T) {
	var empty BytesBitMap
	if !panics(func() { empty.Set(-1, true) }) || empty.Len() != 0 {
		t.Fatalf("Set(-1) must panic without growing the bitmap, got %v", empty.Value())
	}
	if empty.Get(-1) || empty.Get(math.MaxInt) {
		t.Error("out-of-range Get should be false")
	}

	buffer := []byte{0, 0xff, 0xff}
	bm := BytesBitMap_(buffer[:1])
	bm.Set(0, true)
	if buffer[0] != 1 {
		t.Fatal("in-range writes should update the borrowed byte")
	}
	bm.Set(16, true)
	if got := bm.Value(); !slices.Equal(got, []byte{1, 0, 1}) || cap(got) != len(got) {
		t.Fatalf("grown view = %v with capacity %d", got, cap(got))
	}
	if !slices.Equal(buffer, []byte{1, 0xff, 0xff}) {
		t.Fatalf("growth changed the borrowed buffer: %v", buffer)
	}
}

func TestBytes2BitMap(t *testing.T) {
	bm := Bytes2BitMap_(make([]byte, 1))
	bm.Set(0, 3)
	bm.Set(1, 1)
	bm.Set(2, 2)
	if bm.Get(0) != 3 || bm.Get(1) != 1 || bm.Get(2) != 2 {
		t.Fatalf("Bytes2BitMap = %d,%d,%d", bm.Get(0), bm.Get(1), bm.Get(2))
	}
	if bm.Len() != 4 {
		t.Errorf("Len = %d", bm.Len())
	}
	// values >= 1<<2 are ignored by Set
	bm.Set(0, 9)
	if bm.Get(0) != 3 {
		t.Errorf("Set out of range should be ignored, got %d", bm.Get(0))
	}
}

func TestBytes2BitMapBoundsAndGrowth(t *testing.T) {
	bm := Bytes2BitMap_([]byte{1})
	if !panics(func() { bm.Set(math.MinInt, 3) }) || bm.Get(0) != 1 || bm.Len() != 4 {
		t.Fatalf("negative index changed the bitmap: %v", bm.Value())
	}
	if bm.Get(math.MinInt) != 0 || bm.Get(math.MaxInt) != 0 {
		t.Error("out-of-range Get should return zero")
	}
	bm.Set(3, 2)
	bm.Set(4, 3)
	bm.Set(4, 1)
	if got := bm.Value(); !slices.Equal(got, []byte{0b10000001, 1}) || bm.Len() != 8 {
		t.Fatalf("growth or update changed adjacent values: %v", got)
	}
}

func TestNumberBytesCast(t *testing.T) {
	if got := NumberToBytes(int32(0x01020304)); len(got) != 4 {
		t.Fatalf("NumberToBytes len = %d", len(got))
	}
	for _, v := range []int64{0, 1, -1, math.MaxInt64, math.MinInt64, 12345} {
		if got := BytesToNumber[int64](NumberToBytes(v)); got != v {
			t.Errorf("int64 round trip %d -> %d", v, got)
		}
	}
	if got := BytesToNumber[int32]([]byte{1}); got != 0 {
		t.Errorf("short bytes should yield 0, got %d", got)
	}
	f := 3.5
	if got := BytesToNumber[float64](NumberToBytes(f)); got != f {
		t.Errorf("float64 round trip %v -> %v", f, got)
	}

	nums := VecOf[uint16](1, 2, 3)
	bs := NumbersToBytes(nums)
	if len(bs) != 6 {
		t.Fatalf("NumbersToBytes len = %d", len(bs))
	}
	back := BytesToNumbers[uint16](bs)
	if len(back) != 3 || back[0] != 1 || back[2] != 3 {
		t.Errorf("BytesToNumbers = %v", back)
	}
	if !panics(func() { BytesToNumbers[uint16]([]byte{1, 2, 3}) }) {
		t.Error("BytesToNumbers should panic on misaligned input")
	}
}

func TestNumberBytesBulkSafetyAndEdgeCases(t *testing.T) {
	// nil and empty preservation
	if got := NumbersToBytes[uint64](nil); got != nil {
		t.Errorf("NumbersToBytes(nil) = %v, want nil", got)
	}
	if got := NumbersToBytes(Vec[uint64]{}); got == nil || len(got) != 0 {
		t.Errorf("NumbersToBytes(empty) = %#v, want non-nil empty", got)
	}
	if got := BytesToNumbers[uint64](nil); got != nil {
		t.Errorf("BytesToNumbers(nil) = %v, want nil", got)
	}
	if got := BytesToNumbers[uint64]([]byte{}); got == nil || len(got) != 0 {
		t.Errorf("BytesToNumbers(empty) = %#v, want non-nil empty", got)
	}

	// unaligned byte subslice -> properly aligned Vec[uint64], independent storage
	nums := VecOf[uint64](0x0102030405060708, 0x1122334455667788)
	raw := NumbersToBytes(nums)
	nums[0] = 0
	padded := append([]byte{0xff}, raw...)
	unaligned := padded[1:]
	back := BytesToNumbers[uint64](unaligned)
	unaligned[0] ^= 0xff
	if !slices.Equal(back, VecOf[uint64](0x0102030405060708, 0x1122334455667788)) {
		t.Fatalf("BytesToNumbers(unaligned) = %x", back)
	}
	if addr := uintptr(unsafe.Pointer(&back[0])); addr%unsafe.Alignof(uint64(0)) != 0 {
		t.Fatalf("BytesToNumbers result address %#x is not aligned to %d", addr, unsafe.Alignof(uint64(0)))
	}

	// float64 round trip
	floats := VecOf(-0.0, 1.5, math.Inf(1))
	gotFloats := BytesToNumbers[float64](NumbersToBytes(floats))
	if len(gotFloats) != len(floats) ||
		math.Float64bits(gotFloats[0]) != math.Float64bits(floats[0]) ||
		gotFloats[1] != floats[1] ||
		!math.IsInf(gotFloats[2], 1) {
		t.Fatalf("float64 bulk round trip = %v, want %v", gotFloats, floats)
	}
}

func assertNumberBytes[T Number](t *testing.T, value T, leWant []byte) {
	t.Helper()
	beWant := slices.Clone(leWant)
	slices.Reverse(beWant)

	if got := NumberToBytes(value); !slices.Equal(got, beWant) {
		t.Errorf("NumberToBytes(%T(%v)) = %x, want %x", value, value, got, beWant)
	}
	if got := BytesToNumber[T](beWant); got != value {
		t.Errorf("BytesToNumber[%T](%x) = %v, want %v", value, beWant, got, value)
	}
	if got := BytesToNumber[T](beWant[:len(beWant)-1]); got != 0 {
		t.Errorf("short BytesToNumber[%T] = %v, want 0", value, got)
	}
	if got := BytesToNumber[T](append(slices.Clone(beWant), 0xff)); got != value {
		t.Errorf("BytesToNumber[%T] with trailing bytes = %v, want %v", value, got, value)
	}

	if got := NumberToBytesLe(value); !slices.Equal(got, leWant) {
		t.Errorf("NumberToBytesLe(%T(%v)) = %x, want %x", value, value, got, leWant)
	}
	if got := BytesToNumberLe[T](leWant); got != value {
		t.Errorf("BytesToNumberLe[%T](%x) = %v, want %v", value, leWant, got, value)
	}
	if got := BytesToNumberLe[T](leWant[:len(leWant)-1]); got != 0 {
		t.Errorf("short BytesToNumberLe[%T] = %v, want 0", value, got)
	}
	if got := BytesToNumberLe[T](append(slices.Clone(leWant), 0xff)); got != value {
		t.Errorf("BytesToNumberLe[%T] with trailing bytes = %v, want %v", value, got, value)
	}
}

func TestNumberBytesSizes(t *testing.T) {
	assertNumberBytes(t, int8(-2), []byte{0xfe})
	assertNumberBytes(t, uint8(0x81), []byte{0x81})
	assertNumberBytes(t, int16(-2), []byte{0xfe, 0xff})
	assertNumberBytes(t, uint16(0x8102), []byte{0x02, 0x81})
	assertNumberBytes(t, int32(-2), []byte{0xfe, 0xff, 0xff, 0xff})
	assertNumberBytes(t, uint32(0x81020304), []byte{4, 3, 2, 0x81})
	assertNumberBytes(t, int64(-2), []byte{0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	assertNumberBytes(t, uint64(0x8102030405060708), []byte{8, 7, 6, 5, 4, 3, 2, 0x81})
	assertNumberBytes(t, float32(3.5), []byte{0, 0, 0x60, 0x40})
	assertNumberBytes(t, float64(3.5), []byte{0, 0, 0, 0, 0, 0, 0x0c, 0x40})
	intBytes := []byte{0xfe, 0xff, 0xff, 0xff}
	uintBytes := []byte{4, 3, 2, 0x81}
	if ^uint(0)>>32 != 0 {
		intBytes = append(intBytes, 0xff, 0xff, 0xff, 0xff)
		uintBytes = append(uintBytes, 0, 0, 0, 0)
	}
	assertNumberBytes(t, int(-2), intBytes)
	assertNumberBytes(t, uint(0x81020304), uintBytes)
	assertNumberBytes(t, uintptr(0x81020304), uintBytes)
	type customInt32 int32
	assertNumberBytes(t, customInt32(-2), []byte{0xfe, 0xff, 0xff, 0xff})
}

func TestNumberBytesFloatBits(t *testing.T) {
	for _, bits := range []uint32{0, 0x80000000, 0x7f800000, 0xff800000, 0x7fc00001} {
		got := BytesToNumber[float32](NumberToBytes(math.Float32frombits(bits)))
		if math.Float32bits(got) != bits {
			t.Errorf("float32 bits = %x, want %x", math.Float32bits(got), bits)
		}
	}
	for _, bits := range []uint64{0, 0x8000000000000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001} {
		got := BytesToNumber[float64](NumberToBytes(math.Float64frombits(bits)))
		if math.Float64bits(got) != bits {
			t.Errorf("float64 bits = %x, want %x", math.Float64bits(got), bits)
		}
	}
}

func TestUnsafeCastSizeMismatch(t *testing.T) {
	if !panics(func() { UnsafeCast[uint64](uint8(1)) }) {
		t.Error("UnsafeCast should panic when destination is larger")
	}
	if !panics(func() { UnsafeCast[uint8](uint64(1)) }) {
		t.Error("UnsafeCast should panic when destination is smaller")
	}
	if !panics(func() { UnsafeCast[uint16]([2]byte{1, 2}) }) {
		t.Error("UnsafeCast should panic when destination alignment exceeds source (uint16)")
	}
	if !panics(func() { UnsafeCast[uint32]([4]byte{1, 2, 3, 4}) }) {
		t.Error("UnsafeCast should panic when destination alignment exceeds source (uint32)")
	}
	if !panics(func() { UnsafeCast[uint64]([8]byte{1, 2, 3, 4, 5, 6, 7, 8}) }) {
		t.Error("UnsafeCast should panic when destination alignment exceeds source (uint64)")
	}
	// Stricter source alignment to looser destination alignment of equal size is allowed.
	arr := UnsafeCast[[8]byte](uint64(0x0102030405060708))
	if arr == ([8]byte{}) {
		t.Error("UnsafeCast uint64->[8]byte produced zero array")
	}
}

func TestUnsafeCastAndStr(t *testing.T) {
	if UnsafeCast[uint8](int8(-1)) != 255 {
		t.Errorf("UnsafeCast int8->uint8 = %d", UnsafeCast[uint8](int8(-1)))
	}
	if UnsafeCast[int32](uint32(0xffffffff)) != -1 {
		t.Errorf("UnsafeCast uint32->int32 = %d", UnsafeCast[int32](uint32(0xffffffff)))
	}
	if BytesCastNumber[int32]([]byte{0x01, 0x02, 0x03, 0x04}) != 0x01020304 {
		t.Errorf("BytesCastNumber BE = %d", BytesCastNumber[int32]([]byte{1, 2, 3, 4}))
	}
	if BytesCastNumberLe[int32]([]byte{0x01, 0x02, 0x03, 0x04}) != 0x04030201 {
		t.Errorf("BytesCastNumberLe = %d", BytesCastNumberLe[int32]([]byte{1, 2, 3, 4}))
	}
	if BytesCastNumber[int8]([]byte{0xff}) != -1 {
		t.Errorf("BytesCastNumber int8 = %d", BytesCastNumber[int8]([]byte{0xff}))
	}
	if BytesCastNumberLe[uint16]([]byte{0x01, 0x02}) != 0x0201 {
		t.Errorf("BytesCastNumberLe uint16 = %d", BytesCastNumberLe[uint16]([]byte{1, 2}))
	}
	s := "round trip"
	if BytesCastStr(StrCastBytes(s)) != s {
		t.Error("string/bytes cast round trip failed")
	}
}
