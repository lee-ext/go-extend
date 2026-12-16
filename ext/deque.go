package ext

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
)

const _DequeInitCap = 8

var (
	_DequeIndexErr   = errors.New("deque: index out of range")
	_DequeGrowNegErr = errors.New("deque: negative grow count")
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

// DequeOf constructs a Deque from the supplied elements.
func DequeOf[E any](es ...E) Deque[E] {
	if len(es) == 0 {
		return Deque_[E](0)
	}
	data := slices.Clone(es)
	return Deque[E]{&_DequePin[E]{data: data[:cap(data)], head: 0, tail: len(es) - 1}}
}

// Iter returns an iterator over the shared source.
func (d Deque[E]) Iter() Iter[E] {
	return Iter[E]{ts: d}
}

// Get returns the element at index, or none if out of range.
func (d Deque[E]) Get(index int) Opt[E] {
	length := d.Len()
	if index < 0 || index >= length {
		return None[E]()
	}
	index += d.head
	capacity := d.Cap()
	if index >= capacity {
		index -= capacity
	}
	return Some(d.data[index])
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

// PushFronts prepends elements to the front, preserving their argument order.
func (d Deque[E]) PushFronts(elements ...E) {
	if len(elements) == 0 {
		return
	}
	d.Grow(len(elements))
	for i := len(elements) - 1; i >= 0; i-- {
		d.PushFront(elements[i])
	}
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

// PushBacks appends elements to the back in argument order.
func (d Deque[E]) PushBacks(elements ...E) {
	if len(elements) == 0 {
		return
	}
	d.Grow(len(elements))
	for _, value := range elements {
		d.PushBack(value)
	}
}

// PopFront removes the front element, or returns none if empty.
func (d Deque[E]) PopFront() Opt[E] {
	if d.Empty() {
		return None[E]()
	}
	value := d.data[d.head]
	d.data[d.head] = *new(E)
	if d.clearLen() {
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
	d.data[d.tail] = *new(E)
	if d.clearLen() {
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

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (d Deque[E]) ForEachWhile(fn func(E) bool) bool {
	if d.Empty() {
		return true
	}
	if d.head > d.tail {
		for _, e := range d.data[d.head:] {
			if !fn(e) {
				return false
			}
		}
		for _, e := range d.data[:d.tail+1] {
			if !fn(e) {
				return false
			}
		}
	} else {
		for _, e := range d.data[d.head : d.tail+1] {
			if !fn(e) {
				return false
			}
		}
	}
	return true
}

// ToSeq returns a sequence that reads the deque at the start of each traversal.
// Keep the deque unchanged during traversal.
func (d Deque[E]) ToSeq() iter.Seq[E] {
	return func(yield func(E) bool) {
		d.ForEachWhile(yield)
	}
}

// ToSeq2 returns a sequence of zero-based index and value pairs.
// Like ToSeq, it reads the deque at the start of each traversal.
func (d Deque[E]) ToSeq2() iter.Seq2[int, E] {
	return func(yield func(int, E) bool) {
		index := 0
		d.ForEachWhile(func(e E) bool {
			keepGoing := yield(index, e)
			index++
			return keepGoing
		})
	}
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (d Deque[E]) ToVec() Vec[E] {
	if d.Empty() {
		return Vec[E]{}
	}
	data := make(Vec[E], d.Len())
	if d.head > d.tail {
		n := copy(data, d.data[d.head:])
		copy(data[n:], d.data[:d.tail+1])
	} else {
		copy(data, d.data[d.head:d.tail+1])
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
	if d._DequePin == nil {
		return 0
	}
	return cap(d.data)
}

// Fill reports whether the ring buffer has reached capacity.
func (d Deque[E]) Fill() bool {
	return d.Len() == d.Cap()
}

// Empty reports whether the container has no elements.
func (d Deque[E]) Empty() bool {
	return d._DequePin == nil || len(d.data) == 0
}

// Grow reserves capacity for at least n additional elements.
// It panics if n is negative.
func (d Deque[E]) Grow(n int) {
	if n < 0 {
		panic(_DequeGrowNegErr)
	}
	if n == 0 {
		return
	}
	length := d.Len()
	capacity := cap(d.data)
	if capacity-length >= n {
		return
	}
	newCap := max(capacity*2, length+n, _DequeInitCap)
	if length == 0 {
		d.data = make([]E, 0, newCap)
		d.head = 0
		d.tail = 0
		return
	}
	data := make([]E, newCap)
	if d.head > d.tail {
		copied := copy(data, d.data[d.head:])
		copy(data[copied:], d.data[:d.tail+1])
	} else {
		copy(data, d.data[d.head:d.tail+1])
	}
	d.data = data
	d.head = 0
	d.tail = length - 1
}

// Clone returns an independent shallow copy.
func (d Deque[E]) Clone() Deque[E] {
	if d.Empty() {
		return Deque_[E](0)
	}
	data := make([]E, d.Len())
	if d.head > d.tail {
		copied := copy(data, d.data[d.head:])
		copy(data[copied:], d.data[:d.tail+1])
	} else {
		copy(data, d.data[d.head:d.tail+1])
	}
	return Deque[E]{&_DequePin[E]{data: data[:cap(data)], head: 0, tail: len(data) - 1}}
}

// Clear removes all elements while retaining capacity.
func (d Deque[E]) Clear() {
	if d.Empty() {
		return
	}
	clear(d.data)
	d.data = d.data[:0]
	d.head = 0
	d.tail = 0
}

// AppendSelf adds an element and returns the updated container.
func (d Deque[E]) AppendSelf(e E) Deque[E] {
	if d._DequePin == nil {
		d = Deque_[E](_DequeInitCap)
	}
	d.PushBack(e)
	return d
}

// String returns a textual representation.
func (d Deque[E]) String() string {
	if d.Empty() {
		return "deque[]"
	}
	var buf strings.Builder
	buf.WriteString("deque[")
	first := true
	writeElem := func(e E) {
		if !first {
			buf.WriteByte(' ')
		}
		first = false
		fmt.Fprint(&buf, e)
	}
	if d.head > d.tail {
		for _, e := range d.data[d.head:] {
			writeElem(e)
		}
		for _, e := range d.data[:d.tail+1] {
			writeElem(e)
		}
	} else {
		for _, e := range d.data[d.head : d.tail+1] {
			writeElem(e)
		}
	}
	buf.WriteByte(']')
	return buf.String()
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
		d.data = make([]E, 0, _DequeInitCap)
	}
}

func (d Deque[E]) fillLen() bool {
	if d.Empty() {
		d.data = d.data[:d.Cap()]
		return false
	}
	return true
}

func (d Deque[E]) clearLen() bool {
	if d.head == d.tail {
		d.data = d.data[:0]
		d.head = 0
		d.tail = 0
		return false
	}
	return true
}

func (d Deque[E]) realIndex(index int) int {
	length := d.Len()
	if index < 0 || index >= length {
		panic(_DequeIndexErr)
	}
	index += d.head
	capacity := d.Cap()
	if index >= capacity {
		index -= capacity
	}
	return index
}

// MarshalJSONTo encodes the deque elements as a JSON array.
func (d Deque[E]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return err
	}
	if !d.Empty() {
		if d.head > d.tail {
			for _, e := range d.data[d.head:] {
				if err := json.MarshalEncode(enc, e); err != nil {
					return err
				}
			}
			for _, e := range d.data[:d.tail+1] {
				if err := json.MarshalEncode(enc, e); err != nil {
					return err
				}
			}
		} else {
			for _, e := range d.data[d.head : d.tail+1] {
				if err := json.MarshalEncode(enc, e); err != nil {
					return err
				}
			}
		}
	}
	return enc.WriteToken(jsontext.EndArray)
}

// UnmarshalJSONFrom decodes a JSON array or null into the receiver.
func (d *Deque[E]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if d == nil {
		return _UnmarshalJSONNilPtrErr
	}
	switch dec.PeekKind() {
	case jsontext.KindNull:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*d = Deque_[E](0)
		return nil
	case jsontext.KindBeginArray:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		var values []E
		for dec.PeekKind() != jsontext.KindEndArray {
			var elem E
			if err := json.UnmarshalDecode(dec, &elem); err != nil {
				return err
			}
			values = append(values, elem)
		}
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		if len(values) == 0 {
			*d = Deque_[E](0)
		} else {
			tail := len(values) - 1
			*d = Deque[E]{&_DequePin[E]{data: values[:cap(values)], head: 0, tail: tail}}
		}
		return nil
	default:
		kind := dec.PeekKind()
		if err := dec.SkipValue(); err != nil {
			return err
		}
		return fmt.Errorf("deque: expected JSON array or null, got %v", kind)
	}
}
