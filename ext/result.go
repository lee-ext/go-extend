package ext

import (
	"errors"
	"fmt"
)

var (
	_ResBadValueErr = errors.New("result: value must not implement error")
	_ResIsOkErr     = errors.New("result: value is ok")
	_ResIsNoneErr   = errors.New("result: value is none")
	_ResDefaultErr  = errors.New("result: is error")
)

// Res represents a result as a workaround for Go's lack of native tagged unions.
// Values implementing error always represent failure, including when T is an interface.
// A nil interface success value is treated as none; typed nil values remain distinct.
// Constructors accepting a success value panic if its dynamic type implements error,
// even when an error or none result would otherwise be returned.
type Res[T any] struct {
	v any
}

func (r Res[T]) ok() (T, bool) {
	switch v := r.v.(type) {
	case error:
		return *new(T), false
	case T:
		return v, true
	default:
		return *new(T), false
	}
}

// IsOk reports whether the result contains a successful value.
func (r Res[T]) IsOk() bool {
	_, ok := r.ok()
	return ok
}

// IsErr reports whether the result is an error or none.
func (r Res[T]) IsErr() bool {
	return !r.IsOk()
}

// IsNone reports whether the value is none.
func (r Res[T]) IsNone() bool {
	return r.v == nil
}

// ToOpt returns Some on success, or none on error or none.
func (r Res[T]) ToOpt() Opt[T] {
	if v, ok := r.ok(); ok {
		return Some(v)
	}
	return None[T]()
}

// ToVec returns a single-element vector on success, or an empty vector on error or none.
func (r Res[T]) ToVec() Vec[T] {
	if v, ok := r.ok(); ok {
		return VecOf(v)
	}
	return Vec[T]{}
}

// Get returns the successful value or panics with the failure or none error.
func (r Res[T]) Get() T {
	switch v := r.v.(type) {
	case error:
		panic(v)
	case T:
		return v
	case nil:
		panic(_ResIsNoneErr)
	default:
		panic(fmt.Errorf("unknown type: %#v", v))
	}
}

// Get_ returns the successful value, or the zero value on error or none.
func (r Res[T]) Get_() T {
	v, _ := r.ok()
	return v
}

// GetOr returns the successful value, or t on error or none.
func (r Res[T]) GetOr(t T) T {
	if v, ok := r.ok(); ok {
		return v
	}
	return t
}

// GetElse returns the successful value, or calls fn on error or none.
func (r Res[T]) GetElse(fn func() T) T {
	if v, ok := r.ok(); ok {
		return v
	}
	return fn()
}

// GetElseErr returns the successful value, or calls fn with the error or none sentinel.
func (r Res[T]) GetElseErr(fn func(error) T) T {
	switch v := r.v.(type) {
	case error:
		return fn(v)
	case T:
		return v
	default:
		return fn(_ResIsNoneErr)
	}
}

// Or returns r on success, or other on error or none.
func (r Res[T]) Or(other Res[T]) Res[T] {
	if r.IsOk() {
		return r
	}
	return other
}

// OrElse returns r on success, or calls fn with the error or none sentinel.
func (r Res[T]) OrElse(fn func(error) Res[T]) Res[T] {
	switch v := r.v.(type) {
	case error:
		return fn(v)
	case T:
		return r
	default:
		return fn(_ResIsNoneErr)
	}
}

// MapErr transforms an error result with fn, preserving success and none.
func (r Res[T]) MapErr(fn func(error) error) Res[T] {
	switch v := r.v.(type) {
	case error:
		return ResErr[T](fn(v))
	default:
		return r
	}
}

// Err returns the failure, the none error, or the ok sentinel error.
func (r Res[T]) Err() error {
	switch v := r.v.(type) {
	case error:
		return v
	case T:
		return _ResIsOkErr
	default:
		return _ResIsNoneErr
	}
}

// Call calls fn only for a successful result and returns the result.
func (r Res[T]) Call(fn func(T)) Res[T] {
	if v, ok := r.ok(); ok {
		fn(v)
	}
	return r
}

// ErrCall calls fn for an error or none and returns the result.
func (r Res[T]) ErrCall(fn func(err error)) Res[T] {
	switch v := r.v.(type) {
	case error:
		fn(v)
	case T:
		break
	default:
		fn(_ResIsNoneErr)
	}
	return r
}

// D returns the successful value and nil, or the zero value and an error; none returns the none
// sentinel.
func (r Res[T]) D() (T, error) {
	switch v := r.v.(type) {
	case error:
		return *new(T), v
	case T:
		return v, nil
	default:
		return *new(T), _ResIsNoneErr
	}
}

// String returns a textual representation.
func (r Res[T]) String() string {
	switch v := r.v.(type) {
	case nil:
		return "none"
	case error:
		return fmt.Sprintf("err(%v)", v)
	case T:
		return fmt.Sprintf("ok(%v)", v)
	default:
		return fmt.Sprintf("unknown(%#v)", v)
	}
}

// Res_ constructs a result from a value and error; a non-nil error takes precedence after value
// validation.
func Res_[T any](t T, e error) Res[T] {
	v := any(t)
	if _, ok := v.(error); ok {
		panic(_ResBadValueErr)
	}
	if e == nil {
		return Res[T]{v}
	}
	return Res[T]{e}
}

// ResUnit returns a unit success when e is nil, or an error result.
func ResUnit(e error) Res[Unit] {
	if e == nil {
		return Res[Unit]{Unit{}}
	}
	return Res[Unit]{e}
}

// ResOpt constructs an error, successful value, or none according to e and b after value
// validation.
func ResOpt[T any](t T, b bool, e error) Res[T] {
	v := any(t)
	if _, ok := v.(error); ok {
		panic(_ResBadValueErr)
	}
	if e != nil {
		return Res[T]{e}
	}
	if b {
		return Res[T]{v}
	}
	return Res[T]{nil}
}

// ResOk constructs a success and panics if t implements error.
func ResOk[T any](t T) Res[T] {
	v := any(t)
	if _, ok := v.(error); ok {
		panic(_ResBadValueErr)
	}
	return Res[T]{v}
}

// ResErr constructs an error result, substituting a default error when e is nil.
func ResErr[T any](e error) Res[T] {
	if e == nil {
		e = _ResDefaultErr
	}
	return Res[T]{e}
}

// ResNone returns a none result.
func ResNone[T any]() Res[T] {
	return Res[T]{nil}
}

// ResMap maps a successful value and propagates errors and none.
func ResMap[T, R any](r Res[T], fn func(T) Res[R]) Res[R] {
	switch v := r.v.(type) {
	case nil:
		return ResNone[R]()
	case error:
		return Res[R]{v}
	case T:
		return fn(v)
	default:
		return ResErr[R](_ResIsNoneErr)
	}
}

// ResMapVal transforms a successful value with fn and propagates errors and none.
// It panics if fn returns a value implementing error.
func ResMapVal[T, R any](r Res[T], fn func(T) R) Res[R] {
	switch v := r.v.(type) {
	case nil:
		return ResNone[R]()
	case error:
		return Res[R]{v}
	case T:
		return ResOk(fn(v))
	default:
		return ResErr[R](_ResIsNoneErr)
	}
}

// ResTo propagates errors and none to another result type; it panics on success.
func ResTo[R, T any](r Res[T]) Res[R] {
	switch v := r.v.(type) {
	case nil:
		return ResNone[R]()
	case error:
		return Res[R]{v}
	case T:
		panic(_ResIsOkErr)
	default:
		return ResErr[R](_ResIsNoneErr)
	}
}

// ResTry runs fn and converts recovered panics into error results.
// It panics if fn returns normally with a value implementing error.
func ResTry[T any](fn func() T) Res[T] {
	var val T
	if err := func() (err error) {
		defer func() {
			switch r := recover().(type) {
			case nil:
				return
			case error:
				err = r
			default:
				err = fmt.Errorf("panic: %#v", r)
			}
		}()
		val = fn()
		return nil
	}(); err != nil {
		return ResErr[T](err)
	}
	return ResOk(val)
}
