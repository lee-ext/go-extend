package ext

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"unsafe"
)

var (
	_UnmarshalJSONNilPtrErr = errors.New("UnmarshalJSON on nil pointer")
	_OptReservedValueErr    = errors.New("option: value is reserved by the compact encoding")
)

// OptU encodes none as zero and a present value as value+1. The maximum value is reserved.
type OptU[T uint | uint8 | uint16 | uint32 | uint64] struct {
	u T
}

// OptU_ constructs a compact unsigned option using b as the presence flag.
// It panics if b is true and u is the maximum value of T.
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

// Set stores a present value. It panics if u is the maximum value of T.
func (o *OptU[T]) Set(u T) {
	if err := o.set(u); err != nil {
		panic(err)
	}
}

func (o *OptU[T]) set(u T) error {
	if u == ^T(0) {
		return _OptReservedValueErr
	}
	o.u = u + 1
	return nil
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
		return json.Marshal(o.get())
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes an unsigned integer within the supported range.
// A null input leaves the current value unchanged.
func (o *OptU[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](data)
	if err != nil || !present {
		return err
	}
	return o.set(value)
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
// It panics if b is true and i is the minimum value of T.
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

// Set stores a present value. It panics if i is the minimum value of T.
func (o *OptI[T]) Set(i T) {
	if err := o.set(i); err != nil {
		panic(err)
	}
}

func (o *OptI[T]) set(i T) error {
	if i <= 0 {
		i--
		if i > 0 {
			return _OptReservedValueErr
		}
	}
	o.i = i
	return nil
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
		return json.Marshal(o.get())
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a signed integer within the supported range.
// A null input leaves the current value unchanged.
func (o *OptI[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](data)
	if err != nil || !present {
		return err
	}
	return o.set(value)
}

// String returns a textual representation.
func (o OptI[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.get())
	}
	return "none"
}

// OptF encodes none as positive zero and a present positive zero as negative zero.
// Passing negative zero to Set clears the option.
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
		return o.get()
	}
	return f()
}

// MarshalJSON encodes the value as JSON.
func (o OptF[T]) MarshalJSON() ([]byte, error) {
	if o.IsSome() {
		return json.Marshal(o.get())
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a number and treats both signs of zero as present zero.
// A null input leaves the current value unchanged.
func (o *OptF[T]) UnmarshalJSON(data []byte) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](data)
	if err != nil || !present {
		return err
	}
	if value == 0 {
		value = 0
	}
	o.Set(value)
	return nil
}

// String returns a textual representation.
func (o OptF[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.get())
	}
	return "none"
}

func decodeOptNumber[T Number](data []byte) (value T, present bool, err error) {
	if bytes.Equal(bytes.Trim(data, " \t\r\n"), []byte("null")) {
		return value, false, nil
	}
	err = json.Unmarshal(data, &value)
	return value, true, err
}
