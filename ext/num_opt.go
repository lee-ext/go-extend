package ext

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
)

var (
	_UnmarshalJSONNilPtrErr = errors.New("UnmarshalJSONFrom on nil pointer")
	_OptReservedValueErr    = errors.New("option: value is reserved by the compact encoding")
)

// OptU encodes none as zero and a present value as value+1. The maximum value is reserved.
type OptU[T Unsigned] struct {
	u T
}

// OptU_ constructs a compact unsigned option using b as the presence flag.
// It panics if b is true and u is the maximum value of T.
func OptU_[T Unsigned](u T, b bool) OptU[T] {
	o := OptU[T]{}
	if b {
		o.Set(u)
	}
	return o
}

// D returns the value and whether it is present.
func (o OptU[T]) D() (T, bool) {
	if o.IsSome() {
		return o.get(), true
	}
	return 0, false
}

// ToOpt returns the value as an option.
func (o OptU[T]) ToOpt() Opt[T] {
	if o.IsSome() {
		return Some(o.get())
	}
	return None[T]()
}

// IsSome reports whether a value is present.
func (o OptU[T]) IsSome() bool {
	return o.u > 0
}

// IsNone reports whether the value is none.
func (o OptU[T]) IsNone() bool {
	return !o.IsSome()
}

// IsZero reports whether the option is none, for encoding/json/v2 omitzero.
func (o OptU[T]) IsZero() bool {
	return o.IsNone()
}

// Clear resets the option to none.
func (o *OptU[T]) Clear() {
	*o = OptU[T]{}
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
	panic(_OptIsNoneErr)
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

// MarshalJSONTo encodes the value as JSON, or null if none.
func (o OptU[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.IsSome() {
		return json.MarshalEncode(enc, o.get())
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes an unsigned integer within the supported range.
// A null input leaves the current value unchanged.
func (o *OptU[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](dec)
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
type OptI[T Signed] struct {
	i T
}

// OptI_ constructs a compact signed option using b as the presence flag.
// It panics if b is true and i is the minimum value of T.
func OptI_[T Signed](i T, b bool) OptI[T] {
	o := OptI[T]{}
	if b {
		o.Set(i)
	}
	return o
}

// D returns the value and whether it is present.
func (o OptI[T]) D() (T, bool) {
	if o.IsSome() {
		return o.get(), true
	}
	return 0, false
}

// ToOpt returns the value as an option.
func (o OptI[T]) ToOpt() Opt[T] {
	if o.IsSome() {
		return Some(o.get())
	}
	return None[T]()
}

// IsSome reports whether a value is present.
func (o OptI[T]) IsSome() bool {
	return o.i != 0
}

// IsNone reports whether the value is none.
func (o OptI[T]) IsNone() bool {
	return !o.IsSome()
}

// IsZero reports whether the option is none, for encoding/json/v2 omitzero.
func (o OptI[T]) IsZero() bool {
	return o.IsNone()
}

// Clear resets the option to none.
func (o *OptI[T]) Clear() {
	*o = OptI[T]{}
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
	panic(_OptIsNoneErr)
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

// MarshalJSONTo encodes the value as JSON, or null if none.
func (o OptI[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.IsSome() {
		return json.MarshalEncode(enc, o.get())
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes a signed integer within the supported range.
// A null input leaves the current value unchanged.
func (o *OptI[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](dec)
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
// Do not compare OptF values with == or use them as map keys because -0.0 == +0.0.
type OptF[T Float] struct {
	f T
}

// OptF_ constructs a compact floating-point option using b as the presence flag.
func OptF_[T Float](f T, b bool) OptF[T] {
	o := OptF[T]{}
	if b {
		o.Set(f)
	}
	return o
}

// D returns the value and whether it is present.
func (o OptF[T]) D() (T, bool) {
	if o.IsSome() {
		return o.get(), true
	}
	return 0, false
}

// ToOpt returns the value as an option.
func (o OptF[T]) ToOpt() Opt[T] {
	if o.IsSome() {
		return Some(o.get())
	}
	return None[T]()
}

// Equal reports whether o and other have the same presence state and equal values.
func (o OptF[T]) Equal(other OptF[T]) bool {
	oSome, otherSome := o.IsSome(), other.IsSome()
	if !oSome && !otherSome {
		return true
	}
	if oSome != otherSome {
		return false
	}
	return o.get() == other.get()
}

// IsSome reports whether a value is present.
func (o OptF[T]) IsSome() bool {
	if o.f != 0 {
		return true
	}
	return math.Signbit(float64(o.f))
}

// IsNone reports whether the value is none.
func (o OptF[T]) IsNone() bool {
	return !o.IsSome()
}

// IsZero reports whether the option is none, for encoding/json/v2 omitzero.
func (o OptF[T]) IsZero() bool {
	return o.IsNone()
}

// Clear resets the option to none.
func (o *OptF[T]) Clear() {
	*o = OptF[T]{}
}

// Set stores a present value using the compact encoding; passing -0.0 clears the option.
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
	panic(_OptIsNoneErr)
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

// MarshalJSONTo encodes the value as JSON, or null if none.
func (o OptF[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.IsSome() {
		return json.MarshalEncode(enc, o.get())
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes a number and treats both signs of zero as present zero.
// A null input leaves the current value unchanged.
func (o *OptF[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	value, present, err := decodeOptNumber[T](dec)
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

func decodeOptNumber[T Number](dec *jsontext.Decoder) (value T, present bool, err error) {
	if dec.PeekKind() == jsontext.KindNull {
		_, err = dec.ReadToken()
		return value, false, err
	}
	err = json.UnmarshalDecode(dec, &value)
	return value, true, err
}
