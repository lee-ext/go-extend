package ext

import "sync"

// Pool wraps sync.Pool with typed access. It must not be copied after first use.
// Concurrent use is safe.
type Pool[T any] struct {
	p sync.Pool
}

// Pool_ creates a pool that calls fn when no cached value is available.
func Pool_[T any](fn func() T) Pool[T] {
	if fn == nil {
		return Pool[T]{}
	}
	return Pool[T]{p: sync.Pool{
		New: func() any { return fn() },
	}}
}

// Put returns a value to the pool.
func (p *Pool[T]) Put(t T) {
	p.p.Put(t)
}

// Get returns a pooled value or creates one with the configured factory.
// It returns the zero value if neither provides a value.
func (p *Pool[T]) Get() T {
	value := p.p.Get()
	if value == nil {
		return *new(T)
	}
	return value.(T)
}
