package ext

import (
	"fmt"
	"reflect"
)

// Iter wraps a callback iterator; transformations are lazy unless stated otherwise.
type Iter[T any] struct {
	ts Iterator[T]
}

// ForEach calls fn for each element.
func (i Iter[T]) ForEach(fn func(T)) {
	if i.ts == nil {
		return
	}
	i.ts.ForEach(fn)
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i Iter[T]) ForEachWhile(fn func(T) bool) bool {
	if i.ts == nil {
		return true
	}
	return i.ts.ForEachWhile(fn)
}

// Len returns the source's size hint. Filtering and flat mapping may change
// the number of yielded elements, so this is not necessarily an exact count.
func (i Iter[T]) Len() int {
	if i.ts == nil {
		return 0
	}
	return max(i.ts.Len(), 0)
}

// Empty reports whether the source is known to be empty without evaluating
// lazy callbacks. A false result does not guarantee that any element is yielded.
func (i Iter[T]) Empty() bool {
	return i.ts == nil || i.ts.Empty()
}

type _MapIter[T, R any] struct {
	ts Iterator[T]
	fn func(T) R
}

// ForEach calls fn for each element.
func (i _MapIter[T, R]) ForEach(fn func(R)) {
	i.ts.ForEach(func(t T) {
		fn(i.fn(t))
	})
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i _MapIter[T, R]) ForEachWhile(fn func(R) bool) bool {
	return i.ts.ForEachWhile(func(t T) bool {
		return fn(i.fn(t))
	})
}

// Len returns the source length hint.
func (i _MapIter[T, R]) Len() int {
	return i.ts.Len()
}

// Empty reports whether the source is known to be empty.
func (i _MapIter[T, R]) Empty() bool {
	return i.ts.Empty()
}

type _FilterIter[T any] struct {
	ts Iterator[T]
	fn func(T) bool
}

// ForEach calls fn for each element.
func (i _FilterIter[T]) ForEach(fn func(T)) {
	i.ts.ForEach(func(t T) {
		if i.fn(t) {
			fn(t)
		}
	})
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i _FilterIter[T]) ForEachWhile(fn func(T) bool) bool {
	return i.ts.ForEachWhile(func(t T) bool {
		if i.fn(t) {
			return fn(t)
		}
		return true
	})
}

// Len returns the source length hint.
func (i _FilterIter[T]) Len() int {
	return filterLen(i.ts.Len())
}

// Empty reports whether the source is known to be empty.
func (i _FilterIter[T]) Empty() bool {
	return i.ts.Empty()
}

type _FilterMapIter[T, R any] struct {
	ts Iterator[T]
	fn func(T) Opt[R]
}

// ForEach calls fn for each element.
func (i _FilterMapIter[T, R]) ForEach(fn func(R)) {
	i.ts.ForEach(func(t T) {
		if r, b := i.fn(t).D(); b {
			fn(r)
		}
	})
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i _FilterMapIter[T, R]) ForEachWhile(fn func(R) bool) bool {
	return i.ts.ForEachWhile(func(t T) bool {
		if r, b := i.fn(t).D(); b {
			return fn(r)
		}
		return true
	})
}

// Len returns the source length hint.
func (i _FilterMapIter[T, R]) Len() int {
	return filterLen(i.ts.Len())
}

// Empty reports whether the source is known to be empty.
func (i _FilterMapIter[T, R]) Empty() bool {
	return i.ts.Empty()
}

type _FlattenIter[T any, TS Iterator[T]] struct {
	tg    Iterator[TS]
	total int
}

// ForEach calls fn for each element.
func (i _FlattenIter[T, TS]) ForEach(fn func(T)) {
	i.tg.ForEach(func(ts TS) {
		ts.ForEach(fn)
	})
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i _FlattenIter[T, TS]) ForEachWhile(fn func(T) bool) bool {
	return i.tg.ForEachWhile(func(ts TS) bool {
		return ts.ForEachWhile(fn)
	})
}

// Len returns the source length hint.
func (i _FlattenIter[T, TS]) Len() int {
	return i.total
}

// Empty reports whether the outer source is known to be empty.
func (i _FlattenIter[T, TS]) Empty() bool {
	return i.tg.Empty()
}

type _FlatMapIter[T, R any, RS Iterator[R]] struct {
	ts Iterator[T]
	fn func(T) RS
}

// ForEach calls fn for each element.
func (i _FlatMapIter[T, R, RS]) ForEach(fn func(R)) {
	i.ts.ForEach(func(t T) {
		i.fn(t).ForEach(fn)
	})
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (i _FlatMapIter[T, R, RS]) ForEachWhile(fn func(R) bool) bool {
	return i.ts.ForEachWhile(func(t T) bool {
		return i.fn(t).ForEachWhile(fn)
	})
}

// Len returns the source length hint.
func (i _FlatMapIter[T, R, RS]) Len() int {
	return i.ts.Len()
}

// Empty reports whether the source is known to be empty.
func (i _FlatMapIter[T, R, RS]) Empty() bool {
	return i.ts.Empty()
}

// Map lazily transforms elements on each traversal.
func (i Iter[T]) Map[R any](fn func(T) R) Iter[R] {
	if i.ts == nil {
		return Iter[R]{}
	}
	return Iter[R]{ts: _MapIter[T, R]{ts: i.ts, fn: fn}}
}

// Filter lazily yields elements matching fn.
func (i Iter[T]) Filter(fn func(T) bool) Iter[T] {
	if i.ts == nil {
		return Iter[T]{}
	}
	return Iter[T]{ts: _FilterIter[T]{ts: i.ts, fn: fn}}
}

// FilterMap lazily transforms elements and skips none results.
func (i Iter[T]) FilterMap[R any](fn func(T) Opt[R]) Iter[R] {
	if i.ts == nil {
		return Iter[R]{}
	}
	return Iter[R]{ts: _FilterMapIter[T, R]{ts: i.ts, fn: fn}}
}

// FlatMap lazily maps and traverses each nested iterator in one pass.
func (i Iter[T]) FlatMap[R any, RS Iterator[R]](fn func(T) RS) Iter[R] {
	if i.ts == nil {
		return Iter[R]{}
	}
	return Iter[R]{ts: _FlatMapIter[T, R, RS]{ts: i.ts, fn: fn}}
}

// FlatMapEager evaluates fn immediately and retains nested iterators for later traversal.
func (i Iter[T]) FlatMapEager[R any, RS Iterator[R]](fn func(T) RS) Iter[R] {
	total := 0
	rg := Vec_[RS](i.Len())
	i.ForEach(func(t T) {
		rs := fn(t)
		total += max(rs.Len(), 0)
		rg.Append(rs)
	})
	return Iter[R]{ts: _FlattenIter[R, RS]{tg: rg, total: total}}
}

// Flatten flattens nested iterators without caching their values.
// The outer source must support repeated traversal; Flatten panics if its elements do not match RS.
func (i Iter[T]) Flatten[RS Iterator[R], R any]() Iter[R] {
	if rg, b := any(i.ts).(Iterator[RS]); b {
		total := 0
		rg.ForEach(func(rs RS) {
			total += max(rs.Len(), 0)
		})
		return Iter[R]{ts: _FlattenIter[R, RS]{tg: rg, total: total}}
	}
	if i.ts == nil && reflect.TypeFor[T]() == reflect.TypeFor[RS]() {
		return Iter[R]{}
	}
	panic(fmt.Errorf("Iter.Flatten: Iter[%v] element is not %v", reflect.TypeFor[T](), reflect.TypeFor[RS]()))
}

// Collect collects elements into the container created by toFn.
func (i Iter[T]) Collect[RS FromIterator[T, RS]](toFn func(int) RS) RS {
	rs := toFn(i.Len())
	i.ForEach(func(t T) {
		rs = rs.AppendSelf(t)
	})
	return rs
}

// Reduce folds elements into seed using fn.
func (i Iter[T]) Reduce[R any](seed R, fn func(R, T) R) R {
	i.ForEach(func(t T) {
		seed = fn(seed, t)
	})
	return seed
}

// KeyOf pairs each value with the key returned by fn.
func KeyOf[K comparable, V any](fn func(V) K) func(V) KV[K, V] {
	return func(v V) KV[K, V] {
		return KV_(fn(v), v)
	}
}
