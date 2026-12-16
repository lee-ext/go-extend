package ext

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
)

var _OptIsNoneErr = errors.New("option: value is none")

// Opt holds an optional value; its zero value is none.
type Opt[T any] struct {
	v T
	b bool
}

// Opt_ constructs an option using b as the presence flag.
func Opt_[T any](t T, b bool) Opt[T] {
	if b {
		return Opt[T]{t, true}
	}
	return Opt[T]{}
}

// PtrToOpt copies the pointed-to value into an option, or returns none for nil.
func PtrToOpt[T any](ptr *T) Opt[T] {
	if ptr != nil {
		return Some(*ptr)
	}
	return None[T]()
}

// Some constructs a present value.
func Some[T any](t T) Opt[T] {
	return Opt[T]{t, true}
}

// None returns an absent value.
func None[T any]() Opt[T] {
	return Opt[T]{}
}

// D returns the value and whether it is present.
func (o Opt[T]) D() (T, bool) {
	return o.v, o.b
}

// IsSome reports whether a value is present.
func (o Opt[T]) IsSome() bool {
	return o.b
}

// IsNone reports whether the value is none.
func (o Opt[T]) IsNone() bool {
	return !o.b
}

// IsZero reports whether the option is none, for encoding/json/v2 omitzero.
func (o Opt[T]) IsZero() bool {
	return !o.b
}

// ToPtr returns a pointer to a copy of the value when present, or nil when none.
func (o Opt[T]) ToPtr() *T {
	if o.IsSome() {
		v := o.v
		return &v
	}
	return nil
}

// ToVec returns a single-element vector when present, or an empty vector when none.
func (o Opt[T]) ToVec() Vec[T] {
	if o.IsSome() {
		return VecOf(o.v)
	}
	return Vec[T]{}
}

// ToRes returns a success result if present, or an error result using err if none.
// It panics if a present value implements error.
func (o Opt[T]) ToRes(err error) Res[T] {
	if o.IsSome() {
		return ResOk(o.v)
	}
	return ResErr[T](err)
}

// ToResElse returns a success result if present, or calls fn for an error result if none.
// It panics if a present value implements error.
func (o Opt[T]) ToResElse(fn func() error) Res[T] {
	if o.IsSome() {
		return ResOk(o.v)
	}
	return ResErr[T](fn())
}

// Get returns the value or panics if none.
func (o Opt[T]) Get() T {
	if o.IsSome() {
		return o.v
	}
	panic(_OptIsNoneErr)
}

// Get_ returns the value, or the zero value if absent.
func (o Opt[T]) Get_() T {
	return o.v
}

// GetOr returns the value, or t if absent.
func (o Opt[T]) GetOr(t T) T {
	if o.IsSome() {
		return o.v
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (o Opt[T]) GetElse(fn func() T) T {
	if o.IsSome() {
		return o.v
	}
	return fn()
}

// Or returns the option if present, or other if none.
func (o Opt[T]) Or(other Opt[T]) Opt[T] {
	if o.IsSome() {
		return o
	}
	return other
}

// OrElse returns the option if present, or calls fn if none.
func (o Opt[T]) OrElse(fn func() Opt[T]) Opt[T] {
	if o.IsSome() {
		return o
	}
	return fn()
}

// Filter returns the option if present and fn returns true, or none otherwise.
func (o Opt[T]) Filter(fn func(T) bool) Opt[T] {
	if o.IsSome() && fn(o.v) {
		return o
	}
	return None[T]()
}

// Call invokes fn if present and returns the option.
func (o Opt[T]) Call(fn func(T)) Opt[T] {
	if o.IsSome() {
		fn(o.v)
	}
	return o
}

// NoneCall invokes fn if none and returns the option.
func (o Opt[T]) NoneCall(fn func()) Opt[T] {
	if o.IsNone() {
		fn()
	}
	return o
}

// Map transforms a present value with fn, or returns none.
func (o Opt[T]) Map[R any](fn func(T) R) Opt[R] {
	if o.IsSome() {
		return Some(fn(o.v))
	}
	return None[R]()
}

// FlatMap transforms a present value into another option with fn, or returns none.
func (o Opt[T]) FlatMap[R any](fn func(T) Opt[R]) Opt[R] {
	if o.IsSome() {
		return fn(o.v)
	}
	return None[R]()
}

// Clear resets the option to none.
func (o *Opt[T]) Clear() {
	*o = None[T]()
}

// Take returns the current option and resets it to none.
func (o *Opt[T]) Take() Opt[T] {
	prev := *o
	*o = None[T]()
	return prev
}

// MarshalJSONTo encodes the value as JSON, or null if none.
func (o Opt[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.IsSome() {
		return json.MarshalEncode(enc, o.v)
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes a JSON value into Some, or null into none.
func (o *Opt[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	if dec.PeekKind() == jsontext.KindNull {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*o = None[T]()
		return nil
	}
	var value T
	if err := json.UnmarshalDecode(dec, &value); err != nil {
		return err
	}
	*o = Some(value)
	return nil
}

// String returns a textual representation.
func (o Opt[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.v)
	}
	return "none"
}

// NzOpt treats the zero value of T as none.
type NzOpt[T comparable] struct {
	v T
}

// NzOpt_ constructs an option that treats the zero value as none.
func NzOpt_[T comparable](t T) NzOpt[T] {
	return NzOpt[T]{t}
}

// D returns the value and whether it is present.
func (o NzOpt[T]) D() (T, bool) {
	return o.v, o.v != *new(T)
}

// IsSome reports whether a value is present.
func (o NzOpt[T]) IsSome() bool {
	return o.v != *new(T)
}

// IsNone reports whether the value is none.
func (o NzOpt[T]) IsNone() bool {
	return o.v == *new(T)
}

// IsZero reports whether the option is none, for encoding/json/v2 omitzero.
func (o NzOpt[T]) IsZero() bool {
	return o.IsNone()
}

// ToVec returns a single-element vector when present, or an empty vector when none.
func (o NzOpt[T]) ToVec() Vec[T] {
	if o.IsSome() {
		return VecOf(o.v)
	}
	return Vec[T]{}
}

// ToOpt returns the value as an option.
func (o NzOpt[T]) ToOpt() Opt[T] {
	if o.IsSome() {
		return Some(o.v)
	}
	return None[T]()
}

// Get returns the value or panics if none.
func (o NzOpt[T]) Get() T {
	if o.IsSome() {
		return o.v
	}
	panic(_OptIsNoneErr)
}

// Get_ returns the value, or the zero value if absent.
func (o NzOpt[T]) Get_() T {
	return o.v
}

// GetOr returns the value, or t if absent.
func (o NzOpt[T]) GetOr(t T) T {
	if o.IsSome() {
		return o.v
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (o NzOpt[T]) GetElse(fn func() T) T {
	if o.IsSome() {
		return o.v
	}
	return fn()
}

// Clear resets the option to none.
func (o *NzOpt[T]) Clear() {
	*o = NzOpt[T]{}
}

// Take returns the current option and resets it to none.
func (o *NzOpt[T]) Take() NzOpt[T] {
	prev := *o
	*o = NzOpt[T]{}
	return prev
}

// MarshalJSONTo encodes the value as JSON, or null if none.
func (o NzOpt[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if o.IsSome() {
		return json.MarshalEncode(enc, o.v)
	}
	return enc.WriteToken(jsontext.Null)
}

// UnmarshalJSONFrom decodes a JSON value, or null into none.
func (o *NzOpt[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if o == nil {
		return _UnmarshalJSONNilPtrErr
	}
	if dec.PeekKind() == jsontext.KindNull {
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*o = NzOpt[T]{}
		return nil
	}
	var value T
	if err := json.UnmarshalDecode(dec, &value); err != nil {
		return err
	}
	*o = NzOpt[T]{value}
	return nil
}

// String returns a textual representation.
func (o NzOpt[T]) String() string {
	if o.IsSome() {
		return fmt.Sprintf("some(%v)", o.v)
	}
	return "none"
}
