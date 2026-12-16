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

var (
	_OptVecIndexErr       = errors.New("optvec: index out of range")
	_OptVecLenMismatchErr = errors.New("optvec: values and present lengths differ")
)

// OptVec stores optional elements in parallel value and presence slices.
// Copies share backing slices until reallocation.
// Concurrent use is unsafe.
type OptVec[E any] struct {
	values  []E
	present []bool
}

// OptVec_ creates an empty OptVec with the specified capacity.
func OptVec_[E any](capacity int) OptVec[E] {
	return OptVec[E]{
		values:  make([]E, 0, capacity),
		present: make([]bool, 0, capacity),
	}
}

// OptVecInit allocates length slots and optionally initializes them with initFn.
func OptVecInit[E any](length int, initFn ...func(int) Opt[E]) OptVec[E] {
	vec := OptVec[E]{
		values:  make([]E, length),
		present: make([]bool, length),
	}
	if len(initFn) > 0 && initFn[0] != nil {
		fn := initFn[0]
		for i := range length {
			if val, ok := fn(i).D(); ok {
				vec.values[i] = val
				vec.present[i] = true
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
	copiedValues := make([]E, length)
	copiedPresent := slices.Clone(present)
	for i, ok := range copiedPresent {
		if ok {
			copiedValues[i] = values[i]
		}
	}
	return OptVec[E]{
		values:  copiedValues,
		present: copiedPresent,
	}
}

// Iter returns an iterator over the shared source.
func (v OptVec[E]) Iter() Iter[Opt[E]] {
	return Iter[Opt[E]]{ts: v}
}

// ForEach calls fn for each slot.
func (v OptVec[E]) ForEach(fn func(Opt[E])) {
	for i, ok := range v.present {
		if ok {
			fn(Some(v.values[i]))
		} else {
			fn(None[E]())
		}
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v OptVec[E]) ForEachWhile(fn func(Opt[E]) bool) bool {
	for i, ok := range v.present {
		var elem Opt[E]
		if ok {
			elem = Some(v.values[i])
		}
		if !fn(elem) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over all slots as options.
func (v OptVec[E]) ToSeq() iter.Seq[Opt[E]] {
	return func(yield func(Opt[E]) bool) {
		v.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over index and slot option pairs.
func (v OptVec[E]) ToSeq2() iter.Seq2[int, Opt[E]] {
	return func(yield func(int, Opt[E]) bool) {
		for i, ok := range v.present {
			var elem Opt[E]
			if ok {
				elem = Some(v.values[i])
			}
			if !yield(i, elem) {
				return
			}
		}
	}
}

// Len returns the number of slots.
func (v OptVec[E]) Len() int {
	return len(v.values)
}

// Cap returns the slot storage capacity.
func (v OptVec[E]) Cap() int {
	return cap(v.values)
}

// Empty reports whether the container has no slots.
func (v OptVec[E]) Empty() bool {
	return len(v.values) == 0
}

// Count returns the number of present elements.
func (v OptVec[E]) Count() int {
	count := 0
	for _, ok := range v.present {
		if ok {
			count++
		}
	}
	return count
}

// IsSome reports whether the indexed slot is present.
func (v OptVec[E]) IsSome(index int) bool {
	return index >= 0 && index < len(v.values) && v.present[index]
}

// Get returns the indexed element, or none if absent or out of range.
func (v OptVec[E]) Get(index int) Opt[E] {
	if index >= 0 && index < len(v.values) && v.present[index] {
		return Some(v.values[index])
	}
	return None[E]()
}

// First returns the first slot, or none if empty or absent.
func (v OptVec[E]) First() Opt[E] {
	return v.Get(0)
}

// Last returns the last slot, or none if empty or absent.
func (v OptVec[E]) Last() Opt[E] {
	return v.Get(len(v.values) - 1)
}

// Set updates the indexed slot; it panics if index is out of range.
func (v *OptVec[E]) Set(index int, element Opt[E]) {
	if index < 0 || index >= len(v.values) {
		panic(_OptVecIndexErr)
	}
	if val, ok := element.D(); ok {
		v.values[index] = val
		v.present[index] = true
	} else {
		v.values[index] = *new(E)
		v.present[index] = false
	}
}

// SetSome stores a present value at index; it panics if index is out of range.
func (v *OptVec[E]) SetSome(index int, value E) {
	if index < 0 || index >= len(v.values) {
		panic(_OptVecIndexErr)
	}
	v.values[index] = value
	v.present[index] = true
}

// SetNone clears the indexed slot; it panics if index is out of range.
func (v *OptVec[E]) SetNone(index int) {
	if index < 0 || index >= len(v.values) {
		panic(_OptVecIndexErr)
	}
	v.values[index] = *new(E)
	v.present[index] = false
}

// Append appends an optional slot, growing storage if needed.
func (v *OptVec[E]) Append(element Opt[E]) {
	if val, ok := element.D(); ok {
		v.values = append(v.values, val)
		v.present = append(v.present, true)
	} else {
		v.values = append(v.values, *new(E))
		v.present = append(v.present, false)
	}
}

// AppendSome appends a present value, growing storage if needed.
func (v *OptVec[E]) AppendSome(value E) {
	v.values = append(v.values, value)
	v.present = append(v.present, true)
}

// AppendNone appends an absent slot, growing storage if needed.
func (v *OptVec[E]) AppendNone() {
	v.values = append(v.values, *new(E))
	v.present = append(v.present, false)
}

// Appends appends the supplied optional slots.
func (v *OptVec[E]) Appends(elements ...Opt[E]) {
	if len(elements) == 0 {
		return
	}
	v.values = slices.Grow(v.values, len(elements))
	v.present = slices.Grow(v.present, len(elements))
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
	if len(v.values) == 0 {
		return None[E]()
	}
	last := len(v.values) - 1
	var res Opt[E]
	if v.present[last] {
		res = Some(v.values[last])
	}
	v.values[last] = *new(E)
	v.present[last] = false
	v.values = v.values[:last]
	v.present = v.present[:last]
	return res
}

// RemoveAt removes the slot at index.
func (v *OptVec[E]) RemoveAt(index int) {
	v.values = slices.Delete(v.values, index, index+1)
	v.present = slices.Delete(v.present, index, index+1)
}

// RemoveRange removes slots in the half-open range [start, end).
func (v *OptVec[E]) RemoveRange(start, end int) {
	v.values = slices.Delete(v.values, start, end)
	v.present = slices.Delete(v.present, start, end)
}

// SwapRemove removes and returns the slot at index in O(1) time by moving the last slot
// into its position, or returns none if absent or out of range.
func (v *OptVec[E]) SwapRemove(index int) Opt[E] {
	if index < 0 || index >= len(v.values) {
		return None[E]()
	}
	last := len(v.values) - 1
	var removed Opt[E]
	if v.present[index] {
		removed = Some(v.values[index])
	}
	v.values[index] = v.values[last]
	v.present[index] = v.present[last]
	v.values[last] = *new(E)
	v.present[last] = false
	v.values = v.values[:last]
	v.present = v.present[:last]
	return removed
}

// Grow reserves capacity for at least n additional slots.
func (v *OptVec[E]) Grow(n int) {
	v.values = slices.Grow(v.values, n)
	v.present = slices.Grow(v.present, n)
}

// Clip limits capacity to length while retaining the shared backing arrays.
func (v *OptVec[E]) Clip() {
	v.values = slices.Clip(v.values)
	v.present = slices.Clip(v.present)
}

// Reverse reverses all slots in place.
func (v OptVec[E]) Reverse() {
	slices.Reverse(v.values)
	slices.Reverse(v.present)
}

// Clear removes all slots while retaining capacity.
func (v *OptVec[E]) Clear() {
	clear(v.values)
	v.values = v.values[:0]
	clear(v.present)
	v.present = v.present[:0]
}

// Clone returns an independent shallow copy.
func (v OptVec[E]) Clone() OptVec[E] {
	return OptVec[E]{
		values:  slices.Clone(v.values),
		present: slices.Clone(v.present),
	}
}

// ToVec returns a new vector of options; element copies are shallow.
func (v OptVec[E]) ToVec() Vec[Opt[E]] {
	rs := make(Vec[Opt[E]], len(v.values))
	for i, ok := range v.present {
		if ok {
			rs[i] = Some(v.values[i])
		}
	}
	return rs
}

// Values returns a new vector containing only present values in slot order; element copies are shallow.
func (v OptVec[E]) Values() Vec[E] {
	rs := Vec_[E](v.Count())
	for i, ok := range v.present {
		if ok {
			rs = append(rs, v.values[i])
		}
	}
	return rs
}

// String returns a textual representation.
func (v OptVec[E]) String() string {
	if len(v.values) == 0 {
		return "optvec[]"
	}
	var buf strings.Builder
	buf.WriteString("optvec[")
	for i, ok := range v.present {
		if i > 0 {
			buf.WriteByte(' ')
		}
		if ok {
			buf.WriteString("some(")
			fmt.Fprint(&buf, v.values[i])
			buf.WriteByte(')')
		} else {
			buf.WriteString("none")
		}
	}
	buf.WriteByte(']')
	return buf.String()
}

// MarshalJSONTo encodes the slots as a JSON array of values and nulls.
func (v OptVec[E]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return err
	}
	for i, ok := range v.present {
		if ok {
			if err := json.MarshalEncode(enc, v.values[i]); err != nil {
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
