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

func (r Res[T]) IsOk() bool {
	if _, ok := r.v.(error); ok {
		return false
	}
	_, b := r.v.(T)
	return b
}

func (r Res[T]) IsErr() bool {
	return !r.IsOk()
}

func (r Res[T]) IsNone() bool {
	return r.v == nil
}

func (r Res[T]) ToOpt() Opt[T] {
	if r.IsOk() {
		return Some(r.v.(T))
	}
	return None[T]()
}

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

func (r Res[T]) Get_() T {
	if r.IsOk() {
		return r.v.(T)
	}
	return *new(T)
}

func (r Res[T]) GetOr(t T) T {
	if r.IsOk() {
		return r.v.(T)
	}
	return t
}

func (r Res[T]) GetElse(fn func() T) T {
	if r.IsOk() {
		return r.v.(T)
	}
	return fn()
}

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

func (r Res[T]) Call(fn func(T)) Res[T] {
	if r.IsOk() {
		fn(r.v.(T))
	}
	return r
}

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

func Res_[T any](t T, e error) Res[T] {
	if _, ok := any(t).(error); ok {
		panic(_ResBadValueErr)
	}
	if e == nil {
		return Res[T]{t}
	}
	return Res[T]{e}
}

func ResUnit(e error) Res[Unit] {
	if e == nil {
		return Res[Unit]{Unit{}}
	}
	return Res[Unit]{e}
}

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

func ResOk[T any](t T) Res[T] {
	if _, ok := any(t).(error); ok {
		panic(_ResBadValueErr)
	}
	return Res[T]{t}
}

func ResErr[T any](e error) Res[T] {
	if e == nil {
		e = _ResDefaultErr
	}
	return Res[T]{e}
}

func ResNone[T any]() Res[T] {
	return Res[T]{nil}
}

func (r Res[T]) Map[R any](fn func(T) Res[R]) Res[R] {
	if r.IsNone() {
		return ResNone[R]()
	}
	if t, e := r.D(); e != nil {
		return ResErr[R](e)
	} else {
		return fn(t)
	}
}

func (r Res[T]) To[R any]() Res[R] {
	if r.IsNone() {
		return ResNone[R]()
	}
	if r.IsErr() {
		return ResErr[R](r.Err())
	}
	panic(_ResDefaultErr)
}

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
