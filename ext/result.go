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

// IsOk reports whether the result contains a successful value.
func (r Res[T]) IsOk() bool {
	if _, ok := r.v.(error); ok {
		return false
	}
	_, b := r.v.(T)
	return b
}

// IsErr reports whether the result is an error or none.
func (r Res[T]) IsErr() bool {
	return !r.IsOk()
}

// IsNone reports whether the value is none.
func (r Res[T]) IsNone() bool {
	return r.v == nil
}

// ToOpt returns the value as an option.
func (r Res[T]) ToOpt() Opt[T] {
	if r.IsOk() {
		return Some(r.v.(T))
	}
	return None[T]()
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

// Get_ returns the value, or the zero value if absent.
func (r Res[T]) Get_() T {
	if r.IsOk() {
		return r.v.(T)
	}
	return *new(T)
}

// GetOr returns the value, or t if absent.
func (r Res[T]) GetOr(t T) T {
	if r.IsOk() {
		return r.v.(T)
	}
	return t
}

// GetElse returns the value, or calls the fallback if absent.
func (r Res[T]) GetElse(fn func() T) T {
	if r.IsOk() {
		return r.v.(T)
	}
	return fn()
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
	if r.IsOk() {
		fn(r.v.(T))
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

// Res_ constructs a result from a value and error; a non-nil error takes precedence after value
// validation.
func Res_[T any](t T, e error) Res[T] {
	if _, ok := any(t).(error); ok {
		panic(_ResBadValueErr)
	}
	if e == nil {
		return Res[T]{t}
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
	if _, ok := any(t).(error); ok {
		panic(_ResBadValueErr)
	}
	if e != nil {
		return Res[T]{e}
	}
	if b {
		return Res[T]{t}
	}
	return Res[T]{nil}
}

// ResOk constructs a success and panics if t implements error.
func ResOk[T any](t T) Res[T] {
	if _, ok := any(t).(error); ok {
		panic(_ResBadValueErr)
	}
	return Res[T]{t}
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
	if r.IsNone() {
		return ResNone[R]()
	}
	t, e := r.D()
	if e != nil {
		return ResErr[R](e)
	}
	return fn(t)
}

// ResTo propagates errors and none to another result type. It panics on success.
func ResTo[R, T any](r Res[T]) Res[R] {
	if r.IsNone() {
		return ResNone[R]()
	}
	if r.IsErr() {
		return ResErr[R](r.Err())
	}
	panic(_ResDefaultErr)
}

// ResTry runs fn and converts recovered panics into error results.
func ResTry[T any](fn func() T) (res Res[T]) {
	defer func() {
		switch r := recover().(type) {
		case nil:
			return
		case error:
			res = ResErr[T](r)
		default:
			res = ResErr[T](fmt.Errorf("panic: %#v", r))
		}
	}()
	res = ResOk(fn())
	return
}
