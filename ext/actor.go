package ext

import "time"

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
	defer func() {
		r := recover()
		if r != nil {
			time.AfterFunc(time.Second, func() {
				a.receive(deferFn)
			})
			if deferFn != nil {
				deferFn(r)
			}
		}
	}()
	for fn := range a.ch {
		fn()
	}
}

// Launch queues fn, blocking while the queue is full.
func (a Actor) Launch(fn func()) {
	a.ch <- fn
}

// Await queues fn and returns a promise for its result.
// If fn panics, the promise remains pending. Callers must handle task failures
// and timeouts, for example by using CompleteAfter to provide a fallback.
func (a Actor) Await[T any](fn func() T) Promise[T] {
	p := Promise_[T]()
	a.ch <- func() {
		p.Complete(fn())
	}
	return p
}

// Close closes the queue; queued tasks drain. Call once and coordinate with senders.
func (a Actor) Close() {
	close(a.ch)
}
