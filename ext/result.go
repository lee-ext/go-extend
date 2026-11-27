package ext

import (
	"errors"
	"fmt"
)

var (
	_resOkErr      = errors.New("result is ok")
	_resNoneErr    = errors.New("result is none")
	_resDefaultErr = errors.New("result is err")
)

// Res represents a result as a workaround for Go's lack of native tagged unions.
// Do not use any or error as T: errors would be treated as successful values,
// and nil success values would be treated as none.
type Res[T any] struct {
	v any
}

func (r Res[T]) IsOk() bool {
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
	if t, b := r.v.(T); b {
		return Some(t)
	}
	return None[T]()
}

func (r Res[T]) Get() T {
	switch v := r.v.(type) {
	case T:
		return v
	case error:
		panic(v)
	case nil:
		panic(_resNoneErr)
	default:
		panic(fmt.Errorf("unknown type: %#v", v))
	}
}

func (r Res[T]) Get_() T {
	switch v := r.v.(type) {
	case T:
		return v
	default:
		return *new(T)
	}
}

func (r Res[T]) GetOr(t T) T {
	switch v := r.v.(type) {
	case T:
		return v
	default:
		return t
	}
}

func (r Res[T]) GetElse(fn func() T) T {
	switch v := r.v.(type) {
	case T:
		return v
	default:
		return fn()
	}
}

func (r Res[T]) Err() error {
	switch v := r.v.(type) {
	case T:
		return _resOkErr
	case error:
		return v
	default:
		return _resNoneErr
	}
}

func (r Res[T]) Call(fn func(T)) Res[T] {
	if v, b := r.v.(T); b {
		fn(v)
	}
	return r
}

func (r Res[T]) ErrCall(fn func(err error)) Res[T] {
	switch v := r.v.(type) {
	case T:
		break
	case error:
		fn(v)
	default:
		fn(_resNoneErr)
	}
	return r
}

func (r Res[T]) D() (T, error) {
	switch v := r.v.(type) {
	case T:
		return v, nil
	case error:
		return *new(T), v
	default:
		return *new(T), _resNoneErr
	}
}

func Res_[T any](t T, e error) Res[T] {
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
	if e != nil {
		return Res[T]{e}
	}
	if b {
		return Res[T]{t}
	}
	return Res[T]{nil}
}

func ResOk[T any](t T) Res[T] {
	return Res[T]{t}
}

func ResErr[T any](e error) Res[T] {
	if e == nil {
		e = _resDefaultErr
	}
	return Res[T]{e}
}

func ResNone[T any]() Res[T] {
	return Res[T]{nil}
}

func (r Res[T]) Map[R any](fn func(T) Res[R]) Res[R] {
	if t, e := r.D(); e != nil {
		return ResErr[R](e)
	} else {
		return fn(t)
	}
}

func (r Res[T]) To[R any]() Res[R] {
	if r.IsErr() {
		return ResErr[R](r.Err())
	}
	panic(_resDefaultErr)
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
