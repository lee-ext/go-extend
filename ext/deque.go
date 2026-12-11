package ext

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
)

// Deque is a ring buffer whose copies share mutable state. Use Deque_ to initialize it.
// Concurrent use is unsafe.
type Deque[E any] struct {
	*_DequePin[E]
}

type _DequePin[E any] struct {
	data []E
	head int
	tail int
}

// Deque_ creates an empty Deque with the specified capacity.
func Deque_[E any](capacity int) Deque[E] {
	return Deque[E]{&_DequePin[E]{make([]E, 0, capacity), 0, 0}}
}

// DequeOf constructs a container from the supplied elements.
func DequeOf[E any](es ...E) Deque[E] {
	d := Deque_[E](len(es))
	for _, e := range es {
		d.PushBack(e)
	}
	return d
}

// Iter returns an iterator over the shared source.
func (d Deque[E]) Iter() Iter[E] {
	return Iter[E]{ts: d}
}

// Get returns the element at index; it panics if out of range.
func (d Deque[E]) Get(index int) E {
	return d.data[d.realIndex(index)]
}

// Set replaces the element at index; it panics if out of range.
func (d Deque[E]) Set(index int, value E) {
	d.data[d.realIndex(index)] = value
}

// PushFront adds an element to the front.
func (d Deque[E]) PushFront(value E) {
	if d.Fill() {
		d.grow()
	}
	head := d.head
	if d.fillLen() {
		head = change(head, d.Cap(), -1)
	}
	d.data[head] = value
	d.head = head
}

// PushBack adds an element to the back.
func (d Deque[E]) PushBack(value E) {
	if d.Fill() {
		d.grow()
	}
	tail := d.tail
	if d.fillLen() {
		tail = change(tail, d.Cap(), 1)
	}
	d.data[tail] = value
	d.tail = tail
}

// PopFront removes the front element, or returns none if empty.
func (d Deque[E]) PopFront() Opt[E] {
	if d.Empty() {
		return None[E]()
	}
	value := d.data[d.head]
	if d.clearLen() {
		d.data[d.head] = *new(E)
		d.head = change(d.head, d.Cap(), 1)
	}
	return Some(value)
}

// PopBack removes the back element, or returns none if empty.
func (d Deque[E]) PopBack() Opt[E] {
	if d.Empty() {
		return None[E]()
	}
	value := d.data[d.tail]
	if d.clearLen() {
		d.data[d.tail] = *new(E)
		d.tail = change(d.tail, d.Cap(), -1)
	}
	return Some(value)
}

// Front returns the front element, or none if empty.
func (d Deque[E]) Front() Opt[E] {
	if d.Empty() {
		return None[E]()
	}
	return Some(d.data[d.head])
}

// Back returns the back element, or none if empty.
func (d Deque[E]) Back() Opt[E] {
	if d.Empty() {
		return None[E]()
	}
	return Some(d.data[d.tail])
}

// ForEach calls fn for each element.
func (d Deque[E]) ForEach(fn func(E)) {
	if d.Empty() {
		return
	}
	if d.head > d.tail {
		for _, e := range d.data[d.head:] {
			fn(e)
		}
		for _, e := range d.data[:d.tail+1] {
			fn(e)
		}
	} else {
		for _, e := range d.data[d.head : d.tail+1] {
			fn(e)
		}
	}
}

// ForEachWhile calls fn until it returns false or traversal ends.
func (d Deque[E]) ForEachWhile(fn func(E) bool) {
	if d.Empty() {
		return
	}
	if d.head > d.tail {
		for _, e := range d.data[d.head:] {
			if !fn(e) {
				return
			}
		}
		for _, e := range d.data[:d.tail+1] {
			if !fn(e) {
				return
			}
		}
	} else {
		for _, e := range d.data[d.head : d.tail+1] {
			if !fn(e) {
				return
			}
		}
	}
}

// ToSeq returns a sequence over the current elements.
func (d Deque[E]) ToSeq() iter.Seq[E] {
	if d.Empty() {
		return func(func(E) bool) {}
	}
	if d.head > d.tail {
		return func(yield func(E) bool) {
			for _, e := range d.data[d.head:] {
				if !yield(e) {
					return
				}
			}
			for _, e := range d.data[:d.tail+1] {
				if !yield(e) {
					return
				}
			}
		}
	}
	return func(yield func(E) bool) {
		for _, e := range d.data[d.head : d.tail+1] {
			if !yield(e) {
				return
			}
		}
	}
}

// ToSeq2 returns an index-value sequence over the current elements.
func (d Deque[E]) ToSeq2() iter.Seq2[int, E] {
	if d.Empty() {
		return func(func(int, E) bool) {}
	}
	if d.head > d.tail {
		return func(yield func(int, E) bool) {
			for i, e := range d.data[d.head:] {
				if !yield(i, e) {
					return
				}
			}
			offset := len(d.data[d.head:])
			for i, e := range d.data[:d.tail+1] {
				if !yield(offset+i, e) {
					return
				}
			}
		}
	}
	return func(yield func(int, E) bool) {
		for i, e := range d.data[d.head : d.tail+1] {
			if !yield(i, e) {
				return
			}
		}
	}
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (d Deque[E]) ToVec() Vec[E] {
	if d.Empty() {
		return Vec[E]{}
	}
	data := Vec_[E](d.Len())
	if d.head > d.tail {
		data.Appends(d.data[d.head:]...)
		data.Appends(d.data[:d.tail+1]...)
	} else {
		data.Appends(d.data[d.head : d.tail+1]...)
	}
	return data
}

// Len returns the number of elements.
func (d Deque[E]) Len() int {
	if d.Empty() {
		return 0
	}
	length := d.tail - d.head + 1
	if length <= 0 {
		length += d.Cap()
	}
	return length
}

// Cap returns the storage capacity.
func (d Deque[E]) Cap() int {
	return cap(d.data)
}

// Fill reports whether the ring buffer has reached capacity.
func (d Deque[E]) Fill() bool {
	return d.Len() == d.Cap()
}

// Empty reports whether the container has no elements.
func (d Deque[E]) Empty() bool {
	return len(d.data) == 0
}

// AppendSelf adds an element and returns the updated container.
func (d Deque[E]) AppendSelf(e E) Deque[E] {
	d.PushBack(e)
	return d
}

// String returns a textual representation.
func (d Deque[E]) String() string {
	return fmt.Sprintf("deque%v", d.ToVec())
}

func change(index, capacity, change int) int {
	index += change
	if index < 0 {
		index += capacity
	} else if index >= capacity {
		index -= capacity
	}
	return index
}

func (d Deque[E]) grow() {
	capacity := d.Cap()
	if capacity > 0 {
		data := make([]E, capacity*2)
		length := d.Len()
		if d.head > d.tail {
			headData := d.data[d.head:]
			copy(data, headData)
			copy(data[len(headData):], d.data[:d.tail+1])
			d.data = data
		} else {
			copy(data, d.data[d.head:d.tail+1])
			d.data = data
		}
		d.head = 0
		d.tail = length - 1
	} else {
		d.data = make([]E, 1)
	}
}

/*func (d Deque[E]) unsafeEditLen(len int) {
	(*[3]int)(unsafe.Pointer(&d.data))[1] = len
}*/

func (d Deque[E]) fillLen() bool {
	if d.Empty() {
		//d.unsafeEditLen(d.Cap())
		d.data = d.data[:d.Cap()]
		return false
	}
	return true
}

func (d Deque[E]) clearLen() bool {
	if d.head == d.tail {
		//d.unsafeEditLen(0)
		d.data = d.data[:0]
		return false
	}
	return true
}

func (d Deque[E]) realIndex(index int) int {
	length := d.Len()
	if index < 0 || index >= length {
		panic(errors.New("index out of range"))
	}
	index += d.head
	capacity := d.Cap()
	if index >= capacity {
		index -= capacity
	}
	return index
}

// MarshalJSON encodes the value as JSON.
func (d Deque[E]) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.ToVec())
}

// UnmarshalJSON decodes JSON into the receiver.
func (d *Deque[E]) UnmarshalJSON(data []byte) error {
	vec := Vec[E]{}
	err := json.Unmarshal(data, &vec)
	if err == nil {
		*d = DequeOf[E](vec...)
	}
	return err
}
