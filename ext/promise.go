package ext

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

var (
	_PromiseUninitErr  = errors.New("promise: uninitialized promise")
	_PromiseNilFuncErr = errors.New("promise: nil completion function")
)

const (
	_PromisePending    = 0
	_PromiseCompleting = 1
	_PromiseCompleted  = 2
)

// Promise is a copyable handle to a shared, single-assignment result. Use Promise_ to
// initialize it.
// Concurrent use is safe.
type Promise[T any] struct {
	*_PromisePin[T]
}

// _PromisePin keeps synchronization state shared when a Promise handle is copied.
type _PromisePin[T any] struct {
	waiter sync.WaitGroup
	status atomic.Int32
	result T
}

// Pending reports whether completion has not yet been claimed.
func (p Promise[T]) Pending() bool {
	return p.status.Load() == _PromisePending
}

// Completed reports whether the result has been published.
func (p Promise[T]) Completed() bool {
	return p.status.Load() == _PromiseCompleted
}

// Complete publishes v if it wins completion; it reports whether it won.
func (p Promise[T]) Complete(v T) bool {
	if p.status.CompareAndSwap(_PromisePending, _PromiseCompleting) {
		p.result = v
		p.status.Store(_PromiseCompleted)
		p.waiter.Done()
		return true
	}
	return false
}

// CompleteAfter schedules a completion attempt after d; only the winner runs fn.
// The result is published after fn returns normally. Stopping the timer does not complete the
// promise. It panics if p is uninitialized or fn is nil.
func (p Promise[T]) CompleteAfter(d time.Duration, fn func() T) *time.Timer {
	if p._PromisePin == nil {
		panic(_PromiseUninitErr)
	}
	if fn == nil {
		panic(_PromiseNilFuncErr)
	}
	return time.AfterFunc(d, func() {
		if p.status.CompareAndSwap(
			_PromisePending,
			_PromiseCompleting,
		) {
			p.result = fn()
			p.status.Store(_PromiseCompleted)
			p.waiter.Done()
		}
	})
}

// Await blocks until completion and does not support cancellation.
// Use CompleteAfter to schedule a fallback if completion is not guaranteed.
func (p Promise[T]) Await() T {
	p.waiter.Wait()
	return p.result
}

// TryGet returns the published result, or none while incomplete.
func (p Promise[T]) TryGet() Opt[T] {
	if p.status.Load() == _PromiseCompleted {
		return Some(p.result)
	}
	return None[T]()
}

// Promise_ creates a pending Promise.
func Promise_[T any]() Promise[T] {
	p := Promise[T]{&_PromisePin[T]{}}
	p.waiter.Add(1)
	return p
}
