package ext

// Chan is a bidirectional channel with collection helpers.
type Chan[E any] chan E

// Sender is a send-only channel with collection helpers.
type Sender[E any] chan<- E

// Receiver is a receive-only channel with collection helpers.
type Receiver[E any] <-chan E

// Chan_ creates an empty Chan with the specified capacity.
func Chan_[E any](capacity int) Chan[E] {
	return make(chan E, capacity)
}

// Iter returns an iterator over the shared source.
func (c Chan[E]) Iter() Iter[E] {
	return Iter[E]{ts: c}
}

// Split returns send-only and receive-only handles to the same channel.
func (c Chan[E]) Split() (sx Sender[E], rx Receiver[E]) {
	ch := (chan E)(c)
	return ch, ch
}

// Send sends a value, blocking until the channel accepts it.
func (c Chan[E]) Send(e E) {
	c <- e
}

// TrySend attempts a send without blocking; sending on a closed channel panics.
func (c Chan[E]) TrySend(e E) bool {
	select {
	case c <- e:
		return true
	default:
		return false
	}
}

// Len returns the number of buffered elements.
func (c Chan[E]) Len() int {
	return len(c)
}

// Cap returns the storage capacity.
func (c Chan[E]) Cap() int {
	return cap(c)
}

// Full reports whether length equals capacity.
func (c Chan[E]) Full() bool {
	return len(c) == cap(c)
}

// Empty reports whether the container has no elements.
func (c Chan[E]) Empty() bool {
	return len(c) == 0
}

// Close closes the channel. Call once and coordinate with concurrent senders.
func (c Chan[E]) Close() {
	close(c)
}

// AppendSelf adds an element and returns the updated container.
func (c Chan[E]) AppendSelf(element E) Chan[E] {
	c <- element
	return c
}

// Recv receives a value, or none after the channel is closed and drained.
func (c Chan[E]) Recv() Opt[E] {
	e, b := <-c
	return Opt_(e, b)
}

// TryRecv receives without blocking, returning none when empty or closed and drained.
func (c Chan[E]) TryRecv() Opt[E] {
	select {
	case e, b := <-c:
		return Opt_(e, b)
	default:
		return None[E]()
	}
}

// ForEach receives values until the channel is closed and drained.
func (c Chan[E]) ForEach(fn func(E)) {
	for e := range c {
		fn(e)
	}
}

// ForEachWhile receives values until fn returns false or the channel is closed and drained.
func (c Chan[E]) ForEachWhile(fn func(E) bool) {
	for e := range c {
		if !fn(e) {
			return
		}
	}
}

// Send sends a value, blocking until the channel accepts it.
func (c Sender[E]) Send(e E) {
	c <- e
}

// TrySend attempts a send without blocking; sending on a closed channel panics.
func (c Sender[E]) TrySend(e E) bool {
	select {
	case c <- e:
		return true
	default:
		return false
	}
}

// Len returns the number of buffered elements.
func (c Sender[E]) Len() int {
	return len(c)
}

// Cap returns the storage capacity.
func (c Sender[E]) Cap() int {
	return cap(c)
}

// Full reports whether length equals capacity.
func (c Sender[E]) Full() bool {
	return len(c) == cap(c)
}

// Empty reports whether the container has no elements.
func (c Sender[E]) Empty() bool {
	return len(c) == 0
}

// Close closes the channel. Call once and coordinate with concurrent senders.
func (c Sender[E]) Close() {
	close(c)
}

// AppendSelf adds an element and returns the updated container.
func (c Sender[E]) AppendSelf(element E) Sender[E] {
	c <- element
	return c
}

// Iter returns an iterator over the shared source.
func (c Receiver[E]) Iter() Iter[E] {
	return Iter[E]{ts: c}
}

// Recv receives a value, or none after the channel is closed and drained.
func (c Receiver[E]) Recv() Opt[E] {
	e, b := <-c
	return Opt_(e, b)
}

const (
	_ChanEmpty    = 0
	_Received     = 1
	_Disconnected = -1
)

// RecvRes distinguishes a received value, an empty channel, and a closed channel.
type RecvRes[T any] struct {
	v T
	s int8
}

// IsChanEmpty reports that no value was immediately available.
func (r RecvRes[T]) IsChanEmpty() bool {
	return r.s == _ChanEmpty
}

// IsReceived reports that a value was received.
func (r RecvRes[T]) IsReceived() bool {
	return r.s == _Received
}

// IsDisconnected reports that the channel is closed and drained.
func (r RecvRes[T]) IsDisconnected() bool {
	return r.s == _Disconnected
}

// ToOpt returns the value as an option.
func (r RecvRes[T]) ToOpt() Opt[T] {
	return Opt_(r.v, r.s == _Received)
}

// TryRecv receives without blocking and distinguishes empty from closed and drained.
func (c Receiver[E]) TryRecv() RecvRes[E] {
	select {
	case e, b := <-c:
		if b {
			return RecvRes[E]{e, _Received}
		}
		return RecvRes[E]{s: _Disconnected}
	default:
		return RecvRes[E]{s: _ChanEmpty}
	}
}

// ForEach receives values until the channel is closed and drained.
func (c Receiver[E]) ForEach(fn func(E)) {
	for e := range c {
		fn(e)
	}
}

// ForEachWhile receives values until fn returns false or the channel is closed and drained.
func (c Receiver[E]) ForEachWhile(fn func(E) bool) {
	for e := range c {
		if !fn(e) {
			return
		}
	}
}

// Len returns the number of buffered elements.
func (c Receiver[E]) Len() int {
	return len(c)
}

// Cap returns the storage capacity.
func (c Receiver[E]) Cap() int {
	return cap(c)
}

// Full reports whether length equals capacity.
func (c Receiver[E]) Full() bool {
	return len(c) == cap(c)
}

// Empty reports whether the container has no elements.
func (c Receiver[E]) Empty() bool {
	return len(c) == 0
}
