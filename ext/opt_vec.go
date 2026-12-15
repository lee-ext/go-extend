package ext

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
)

var (
	_OptVecIndexErr       = errors.New("optvec: index out of range")
	_OptVecLenMismatchErr = errors.New("optvec: values and present lengths differ")
)

// OptVec stores optional elements in parallel value and presence slices.
// Copies share backing slices until reallocation.
// Concurrent use is unsafe.
type OptVec[E any] struct {
	opt []bool
	es  []E
}

// OptVec_ creates an empty OptVec with the specified capacity.
func OptVec_[E any](capacity int) OptVec[E] {
	return OptVec[E]{
		opt: make([]bool, 0, capacity),
		es:  make([]E, 0, capacity),
	}
}

// OptVecInit allocates length slots and optionally initializes them with initFn.
func OptVecInit[E any](length int, initFn ...func(int) Opt[E]) OptVec[E] {
	vec := OptVec[E]{
		opt: make([]bool, length),
		es:  make([]E, length),
	}
	if len(initFn) > 0 && initFn[0] != nil {
		fn := initFn[0]
		for i := range length {
			if val, ok := fn(i).D(); ok {
				vec.es[i] = val
				vec.opt[i] = true
			}
		}
	}
	return vec
}

// OptVecOf constructs an OptVec from the supplied options.
func OptVecOf[E any](es ...Opt[E]) OptVec[E] {
	vec := OptVec_[E](len(es))
	vec.Appends(es...)
	return vec
}

// OptVecFrom constructs an OptVec with independent storage from parallel value and presence slices.
// It panics if values and present have different lengths.
func OptVecFrom[E any](values []E, present []bool) OptVec[E] {
	if len(values) != len(present) {
		panic(_OptVecLenMismatchErr)
	}
	length := len(values)
	if length == 0 {
		return OptVec[E]{}
	}
	es := make([]E, length)
	opt := slices.Clone(present)
	for i, ok := range opt {
		if ok {
			es[i] = values[i]
		}
	}
	return OptVec[E]{
		opt: opt,
		es:  es,
	}
}

// Iter returns an iterator over the shared source.
func (v OptVec[E]) Iter() Iter[Opt[E]] {
	return Iter[Opt[E]]{ts: v}
}

// ForEach calls fn for each slot.
func (v OptVec[E]) ForEach(fn func(Opt[E])) {
	for i, ok := range v.opt {
		if ok {
			fn(Some(v.es[i]))
		} else {
			fn(None[E]())
		}
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v OptVec[E]) ForEachWhile(fn func(Opt[E]) bool) bool {
	for i, ok := range v.opt {
		var opt Opt[E]
		if ok {
			opt = Some(v.es[i])
		}
		if !fn(opt) {
			return false
		}
	}
	return true
}

// Len returns the number of slots.
func (v OptVec[E]) Len() int {
	return len(v.es)
}

// Cap returns the slot storage capacity.
func (v OptVec[E]) Cap() int {
	return cap(v.es)
}

// Empty reports whether the container has no slots.
func (v OptVec[E]) Empty() bool {
	return len(v.es) == 0
}

// Count returns the number of present elements.
func (v OptVec[E]) Count() int {
	count := 0
	for _, ok := range v.opt {
		if ok {
			count++
		}
	}
	return count
}

// IsSome reports whether the indexed slot is present.
func (v OptVec[E]) IsSome(index int) bool {
	return index >= 0 && index < len(v.es) && v.opt[index]
}

// Get returns the indexed element, or none if absent or out of range.
func (v OptVec[E]) Get(index int) Opt[E] {
	if index >= 0 && index < len(v.es) && v.opt[index] {
		return Some(v.es[index])
	}
	return None[E]()
}

// First returns the first slot, or none if empty or absent.
func (v OptVec[E]) First() Opt[E] {
	return v.Get(0)
}

// Last returns the last slot, or none if empty or absent.
func (v OptVec[E]) Last() Opt[E] {
	return v.Get(len(v.es) - 1)
}

// Set updates the indexed slot; it panics if index is out of range.
func (v *OptVec[E]) Set(index int, element Opt[E]) {
	if index < 0 || index >= len(v.es) {
		panic(_OptVecIndexErr)
	}
	if val, ok := element.D(); ok {
		v.es[index] = val
		v.opt[index] = true
	} else {
		v.es[index] = *new(E)
		v.opt[index] = false
	}
}

// SetSome stores a present value at index; it panics if index is out of range.
func (v *OptVec[E]) SetSome(index int, value E) {
	if index < 0 || index >= len(v.es) {
		panic(_OptVecIndexErr)
	}
	v.es[index] = value
	v.opt[index] = true
}

// SetNone clears the indexed slot; it panics if index is out of range.
func (v *OptVec[E]) SetNone(index int) {
	if index < 0 || index >= len(v.es) {
		panic(_OptVecIndexErr)
	}
	v.es[index] = *new(E)
	v.opt[index] = false
}

// Append appends an optional slot, growing storage if needed.
func (v *OptVec[E]) Append(element Opt[E]) {
	if val, ok := element.D(); ok {
		v.es = append(v.es, val)
		v.opt = append(v.opt, true)
	} else {
		v.es = append(v.es, *new(E))
		v.opt = append(v.opt, false)
	}
}

// Appends appends the supplied optional slots.
func (v *OptVec[E]) Appends(elements ...Opt[E]) {
	if len(elements) == 0 {
		return
	}
	v.es = slices.Grow(v.es, len(elements))
	v.opt = slices.Grow(v.opt, len(elements))
	for _, element := range elements {
		v.Append(element)
	}
}

// AppendSelf adds an optional slot and returns the updated container.
func (v OptVec[E]) AppendSelf(element Opt[E]) OptVec[E] {
	v.Append(element)
	return v
}

// Pop removes and returns the last slot, or none if empty or absent.
func (v *OptVec[E]) Pop() Opt[E] {
	if len(v.es) == 0 {
		return None[E]()
	}
	last := len(v.es) - 1
	var res Opt[E]
	if v.opt[last] {
		res = Some(v.es[last])
	}
	v.es[last] = *new(E)
	v.opt[last] = false
	v.es = v.es[:last]
	v.opt = v.opt[:last]
	return res
}

// Clear removes all slots while retaining capacity.
func (v *OptVec[E]) Clear() {
	clear(v.es)
	v.es = v.es[:0]
	clear(v.opt)
	v.opt = v.opt[:0]
}

// Clone returns an independent shallow copy.
func (v OptVec[E]) Clone() OptVec[E] {
	return OptVec[E]{
		opt: slices.Clone(v.opt),
		es:  slices.Clone(v.es),
	}
}

// ToVec returns a new vector of options; element copies are shallow.
func (v OptVec[E]) ToVec() Vec[Opt[E]] {
	rs := make(Vec[Opt[E]], len(v.es))
	for i, ok := range v.opt {
		if ok {
			rs[i] = Some(v.es[i])
		}
	}
	return rs
}

// MarshalJSONTo encodes the slots as a JSON array of values and nulls.
func (v OptVec[E]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return err
	}
	for i, ok := range v.opt {
		if ok {
			if err := json.MarshalEncode(enc, v.es[i]); err != nil {
				return err
			}
		} else {
			if err := enc.WriteToken(jsontext.Null); err != nil {
				return err
			}
		}
	}
	return enc.WriteToken(jsontext.EndArray)
}

// UnmarshalJSONFrom decodes a JSON array or null into the receiver.
func (v *OptVec[E]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if v == nil {
		return _UnmarshalJSONNilPtrErr
	}
	switch dec.PeekKind() {
	case jsontext.KindNull:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*v = OptVec[E]{}
		return nil
	case jsontext.KindBeginArray:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		var next OptVec[E]
		for dec.PeekKind() != jsontext.KindEndArray {
			var elem Opt[E]
			if err := json.UnmarshalDecode(dec, &elem); err != nil {
				return err
			}
			next.Append(elem)
		}
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*v = next
		return nil
	default:
		kind := dec.PeekKind()
		if err := dec.SkipValue(); err != nil {
			return err
		}
		return fmt.Errorf("optvec: expected JSON array or null, got %v", kind)
	}
}
