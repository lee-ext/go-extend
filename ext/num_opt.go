package ext

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"unsafe"
)

var _UnmarshalJSONNilPtrErr = errors.New("UnmarshalJSON on nil pointer")

// OptU encodes none as zero and a present value as value+1. The maximum value is reserved.
type OptU[T uint | uint8 | uint16 | uint32 | uint64] struct {
	u T
}

// OptU_ constructs a compact unsigned option using b as the presence flag.
func OptU_[T uint | uint8 | uint16 | uint32 | uint64](u T, b bool) OptU[T] {
	o := OptU[T]{}
	if b {
		o.Set(u)
	}
	return o
}

// IsSome reports whether a value is present.
func (o OptU[T]) IsSome() bool {
	return o.u > 0
}

// IsNone reports whether the value is none.
func (o OptU[T]) IsNone() bool {
	return !o.IsSome()
}

// Set stores a present value using the compact encoding.
func (o *OptU[T]) Set(u T) {
	o.u = u + 1
}

func (o OptU[T]) get() T {
	return o.u - 1
}

// Get returns the value or panics if none.
func (o OptU[T]) Get() T {
	if o.IsSome() {
		return o.get()
	}
	panic(errors.New("option is none"))
}

// Get_ returns the value, or the zero value if absent.
func (o OptU[T]) Get_() T {
	if o.IsSome() {
		return o.get()
	}
	return T(0)
}

// GetOr returns the value, or t if absent.
func (o OptU[T]) GetOr(t T) T {
	if o.IsSome() {
		return o.get()
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (o OptU[T]) GetElse(f func() T) T {
	if o.IsSome() {
		return o.get()
	}
	return f()
}

// MarshalJSON encodes the value as JSON.
func (o OptU[T]) MarshalJSON() ([]byte, error) {
	if o.IsSome() {
		return []byte(intToStr[T](o.get())), nil
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a number; null leaves the current value unchanged.
func (o *OptU[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	str := string(data)
	if str != "null" {
		u, err := strToInt[T](str)
		if err != nil {
			return err
		}
		o.u = u + 1
	}
	return nil
}

// String returns a textual representation.
func (o OptU[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.get())
	}
	return "none"
}

// OptI encodes none as zero by shifting nonpositive values. The minimum value is reserved.
type OptI[T int | int8 | int16 | int32 | int64] struct {
	i T
}

// OptI_ constructs a compact signed option using b as the presence flag.
func OptI_[T int | int8 | int16 | int32 | int64](i T, b bool) OptI[T] {
	o := OptI[T]{}
	if b {
		o.Set(i)
	}
	return o
}

// IsSome reports whether a value is present.
func (o OptI[T]) IsSome() bool {
	return o.i != 0
}

// IsNone reports whether the value is none.
func (o OptI[T]) IsNone() bool {
	return !o.IsSome()
}

// Set stores a present value using the compact encoding.
func (o *OptI[T]) Set(i T) {
	if i <= 0 {
		i -= 1
	}
	o.i = i
}

func (o OptI[T]) get() T {
	if o.i < 0 {
		o.i += 1
	}
	return o.i
}

// Get returns the value or panics if none.
func (o OptI[T]) Get() T {
	if o.IsSome() {
		return o.get()
	}
	panic(errors.New("option is none"))
}

// Get_ returns the value, or the zero value if absent.
func (o OptI[T]) Get_() T {
	if o.IsSome() {
		return o.get()
	}
	return T(0)
}

// GetOr returns the value, or t if absent.
func (o OptI[T]) GetOr(t T) T {
	if o.IsSome() {
		return o.get()
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (o OptI[T]) GetElse(f func() T) T {
	if o.IsSome() {
		return o.get()
	}
	return f()
}

// MarshalJSON encodes the value as JSON.
func (o OptI[T]) MarshalJSON() ([]byte, error) {
	if o.IsSome() {
		return []byte(intToStr[T](o.get())), nil
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a number; null leaves the current value unchanged.
func (o *OptI[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	str := string(data)
	if str != "null" {
		i, err := strToInt[T](str)
		if err != nil {
			return err
		}
		o.Set(i)
	}
	return nil
}

// String returns a textual representation.
func (o OptI[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.get())
	}
	return "none"
}

// OptF encodes none as positive zero and a present positive zero as negative zero.
// A negative-zero input becomes none.
type OptF[T float32 | float64] struct {
	f T
}

// OptF_ constructs a compact floating-point option using b as the presence flag.
func OptF_[T float32 | float64](f T, b bool) OptF[T] {
	o := OptF[T]{}
	if b {
		o.Set(f)
	}
	return o
}

// Opt converts to a regular option; it panics if none.
func (o OptF[T]) Opt() Opt[T] {
	return Opt_(o.Get(), o.IsSome())
}

// IsSome reports whether a value is present.
func (o OptF[T]) IsSome() bool {
	if o.f != 0 {
		return true
	}
	switch unsafe.Sizeof(o.f) {
	case 4:
		return math.Float32bits(float32(o.f))&(1<<31) != 0
	case 8:
		return math.Float64bits(float64(o.f))&(1<<63) != 0
	default:
		return false
	}
}

// IsNone reports whether the value is none.
func (o OptF[T]) IsNone() bool {
	return !o.IsSome()
}

// Set stores a present value using the compact encoding.
func (o *OptF[T]) Set(f T) {
	if f == 0 {
		f = -f
	}
	o.f = f
}

func (o OptF[T]) get() T {
	if o.f == 0 {
		o.f = -o.f
	}
	return o.f
}

// Get returns the value or panics if none.
func (o OptF[T]) Get() T {
	if o.IsSome() {
		return o.get()
	}
	panic(errors.New("option is none"))
}

// Get_ returns the value, or the zero value if absent.
func (o OptF[T]) Get_() T {
	if o.IsSome() {
		return o.get()
	}
	return T(0)
}

// GetOr returns the value, or t if absent.
func (o OptF[T]) GetOr(t T) T {
	if o.IsSome() {
		return o.get()
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (o OptF[T]) GetElse(f func() T) T {
	if o.IsSome() {
		return o.f
	}
	return f()
}

// MarshalJSON encodes the value as JSON.
func (o OptF[T]) MarshalJSON() ([]byte, error) {
	if o.IsSome() {
		return []byte(floatToStr(o.f)), nil
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a number; null leaves the current value unchanged.
func (o *OptF[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	str := string(data)
	if str != "null" {
		f, err := strToFloat[T](str)
		if err != nil {
			return err
		}
		o.Set(f)
	}
	return nil
}

// String returns a textual representation.
func (o OptF[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.get())
	}
	return "none"
}

func intToStr[T Integer](i T) string {
	return strconv.FormatInt(int64(i), 10)
}

func strToInt[T Integer](s string) (T, error) {
	size := int(unsafe.Sizeof(*new(T)))
	i, err := strconv.ParseInt(s, 10, size*8)
	return T(i), err
}

func floatToStr[T Float](f T) string {
	size := int(unsafe.Sizeof(*new(T)))
	return strconv.FormatFloat(float64(f), 'f', -1, size*8)
}

func strToFloat[T Float](s string) (T, error) {
	size := int(unsafe.Sizeof(*new(T)))
	f, err := strconv.ParseFloat(s, size*8)
	return T(f), err
}
