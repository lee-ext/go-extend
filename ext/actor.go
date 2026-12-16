package ext

import (
	"errors"
	"time"
)

var _ActorNilTaskErr = errors.New("actor: nil task")

// Actor runs queued functions serially and restarts after a recovered task panic.
type Actor struct {
	ch chan func()
}

// Actor_ creates an actor with the specified queue capacity and panic handler.
func Actor_(capacity int, deferFn func(any)) Actor {
	actor := Actor{make(chan func(), capacity)}
	go actor.receive(deferFn)
	return actor
}

func (a Actor) receive(deferFn func(any)) {
	for {
		panicked := false
		func() {
			defer func() {
				if r := recover(); r != nil {
					panicked = true
					if deferFn != nil {
						deferFn(r)
					}
				}
			}()
			for fn := range a.ch {
				fn()
			}
		}()
		if !panicked {
			return
		}
		time.Sleep(time.Second)
	}
}

// Launch queues fn, blocking while the queue is full. It panics if fn is nil.
func (a Actor) Launch(fn func()) {
	if fn == nil {
		panic(_ActorNilTaskErr)
	}
	a.ch <- fn
}

// ActorAwait queues fn on a and returns a promise for its result. It panics if fn is nil.
// If fn panics, the promise remains pending. Callers must handle task failures
// and timeouts, for example by using CompleteAfter to provide a fallback.
func ActorAwait[T any](a Actor, fn func() T) Promise[T] {
	if fn == nil {
		panic(_ActorNilTaskErr)
	}
	p := Promise_[T]()
	a.Launch(func() {
		p.Complete(fn())
	})
	return p
}

// Close closes the queue; queued tasks drain. Call once and coordinate with senders.
func (a Actor) Close() {
	close(a.ch)
}
