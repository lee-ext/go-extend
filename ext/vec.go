package ext

import (
	"bytes"
	"encoding/json"
	"errors"
	"iter"
	"math/rand/v2"
	"slices"
	"sort"
)

var _VecByteArrayErr = errors.New("vec: expected a base64 string for a byte vector")

// Vec is a slice-backed vector. Copies share the backing array.
// Concurrent use is unsafe.
type Vec[E any] []E

// Vec_ creates an empty Vec with the specified capacity.
func Vec_[E any](capacity int) Vec[E] {
	return make(Vec[E], 0, capacity)
}

// VecInit allocates length elements and optionally initializes them with initFn.
func VecInit[E any](length int, initFn ...func(int) E) Vec[E] {
	vec := make(Vec[E], length)
	if len(initFn) > 0 && initFn[0] != nil {
		fn := initFn[0]
		for i := range length {
			vec[i] = fn(i)
		}
	}
	return vec
}

// VecOf wraps es without copying. A spread slice remains shared until reallocation; synchronize
// concurrent access.
func VecOf[E any](es ...E) Vec[E] {
	return es
}

// Iter returns an iterator over the shared source.
func (v Vec[E]) Iter() Iter[E] {
	return Iter[E]{ts: v}
}

// ForEach calls fn for each element.
func (v Vec[E]) ForEach(fn func(E)) {
	for _, e := range v {
		fn(e)
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v Vec[E]) ForEachWhile(fn func(E) bool) bool {
	for _, e := range v {
		if !fn(e) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (v Vec[E]) Len() int {
	return len(v)
}

// Empty reports whether the container has no elements.
func (v Vec[E]) Empty() bool {
	return len(v) == 0
}

// AppendSelf adds an element and returns the updated container.
func (v Vec[E]) AppendSelf(element E) Vec[E] {
	return append(v, element)
}

// Cap returns the storage capacity.
func (v Vec[E]) Cap() int {
	return cap(v)
}

// Get returns the indexed element, or none if out of range.
func (v Vec[E]) Get(index int) Opt[E] {
	if index >= 0 && index < v.Len() {
		return Some(v[index])
	}
	return None[E]()
}

// First returns the first element, or none if empty.
func (v Vec[E]) First() Opt[E] {
	if v.Empty() {
		return None[E]()
	}
	return Some(v[0])
}

// Last returns the last element, or none if empty.
func (v Vec[E]) Last() Opt[E] {
	if v.Empty() {
		return None[E]()
	}
	return Some(v[v.Len()-1])
}

// Pop removes and returns the last element, or none if empty.
func (v *Vec[E]) Pop() Opt[E] {
	if v.Empty() {
		return None[E]()
	}
	index := v.Len() - 1
	last := (*v)[index]
	(*v)[index] = *new(E)
	*v = (*v)[:index]
	return Some(last)
}

// Append appends an element, growing storage if needed.
func (v *Vec[E]) Append(element E) {
	*v = append(*v, element)
}

// Appends appends the supplied elements.
func (v *Vec[E]) Appends(elements ...E) {
	*v = append(*v, elements...)
}

// Clear removes all elements.
func (v *Vec[E]) Clear() {
	clear(*v)
	*v = (*v)[:0]
}

// Insert inserts elements at index.
func (v *Vec[E]) Insert(index int, elements ...E) {
	*v = slices.Insert(*v, index, elements...)
}

// Replace replaces elements in the half-open range [start, end).
func (v *Vec[E]) Replace(start, end int, elements ...E) {
	*v = slices.Replace(*v, start, end, elements...)
}

// Repeat replaces the slice with count repetitions of its elements.
func (v *Vec[E]) Repeat(count int) {
	*v = slices.Repeat(*v, count)
}

// RemoveAt removes the element at index.
func (v *Vec[E]) RemoveAt(index int) {
	*v = slices.Delete(*v, index, index+1)
}

// RemoveRange removes elements in the half-open range [start, end).
func (v *Vec[E]) RemoveRange(start, end int) {
	*v = slices.Delete(*v, start, end)
}

// DeleteFunc removes all elements for which fn returns true.
func (v *Vec[E]) DeleteFunc(fn func(E) bool) {
	*v = slices.DeleteFunc(*v, fn)
}

// SwapRemove removes and returns the element at index in O(1) time by moving the last element
// into its slot, or returns none if index is out of range.
func (v *Vec[E]) SwapRemove(index int) Opt[E] {
	if index < 0 || index >= len(*v) {
		return None[E]()
	}
	last := len(*v) - 1
	removed := (*v)[index]
	(*v)[index] = (*v)[last]
	(*v)[last] = *new(E)
	*v = (*v)[:last]
	return Some(removed)
}

// Grow reserves capacity for at least n additional elements.
func (v *Vec[E]) Grow(n int) {
	*v = slices.Grow(*v, n)
}

// Clip limits capacity to length while retaining the shared backing array.
func (v *Vec[E]) Clip() {
	*v = slices.Clip(*v)
}

// Clone returns an independent shallow copy.
func (v Vec[E]) Clone() Vec[E] {
	return slices.Clone(v)
}

// Reverse reverses elements in place.
func (v Vec[E]) Reverse() {
	slices.Reverse(v)
}

// Shuffle shuffles elements uniformly in place.
func (v Vec[E]) Shuffle() {
	for i := len(v) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		v[i], v[j] = v[j], v[i]
	}
}

// CompactFunc removes consecutive elements considered equal by eq.
func (v *Vec[E]) CompactFunc(eq func(E, E) bool) {
	*v = slices.CompactFunc(*v, eq)
}

// EqualFunc reports whether v and other have equal lengths and elements equal under eq.
func (v Vec[E]) EqualFunc(other Vec[E], eq func(E, E) bool) bool {
	return slices.EqualFunc(v, other, eq)
}

// IndexFunc returns the first index matching f, or -1.
func (v Vec[E]) IndexFunc(f func(E) bool) int {
	return slices.IndexFunc(v, f)
}

// LastIndexFunc returns the last index matching f, or -1.
func (v Vec[E]) LastIndexFunc(f func(E) bool) int {
	for i := len(v) - 1; i >= 0; i-- {
		if f(v[i]) {
			return i
		}
	}
	return -1
}

// ToSeq returns a standard Go iterator over elements of v.
func (v Vec[E]) ToSeq() iter.Seq[E] {
	return slices.Values(v)
}

// ToSeq2 returns a standard Go iterator over index-element pairs of v.
func (v Vec[E]) ToSeq2() iter.Seq2[int, E] {
	return slices.All(v)
}

// ContainsFunc reports whether any element matches f.
func (v Vec[E]) ContainsFunc(f func(E) bool) bool {
	return slices.ContainsFunc(v, f)
}

// SortFunc sorts elements in place using cmp.
func (v Vec[E]) SortFunc(cmp func(a, b E) int) {
	slices.SortFunc(v, cmp)
}

// SortStableFunc sorts elements stably in place using cmp.
func (v Vec[E]) SortStableFunc(cmp func(a, b E) int) {
	slices.SortStableFunc(v, cmp)
}

// IsSortedFunc reports whether elements are sorted using cmp.
func (v Vec[E]) IsSortedFunc(cmp func(a, b E) int) bool {
	return slices.IsSortedFunc(v, cmp)
}

// BinarySearchFunc searches elements sorted according to cmp.
func (v Vec[E]) BinarySearchFunc(target E, cmp func(a, b E) int) (int, bool) {
	return slices.BinarySearchFunc(v, target, cmp)
}

// MaxFunc returns the largest element according to cmp and panics if empty.
func (v Vec[E]) MaxFunc(cmp func(a, b E) int) E {
	return slices.MaxFunc(v, cmp)
}

// MinFunc returns the smallest element according to cmp and panics if empty.
func (v Vec[E]) MinFunc(cmp func(a, b E) int) E {
	return slices.MinFunc(v, cmp)
}

// RevVec provides reverse traversal, indexed access, search, endpoints, and JSON for a shared vector.
// Concurrent use is unsafe.
type RevVec[E any] struct {
	vec Vec[E]
}

// ToReverse returns a reverse traversal view sharing the backing array.
func (v Vec[E]) ToReverse() RevVec[E] {
	return RevVec[E]{vec: v}
}

// Iter returns an iterator over the shared source.
func (v RevVec[E]) Iter() Iter[E] {
	return Iter[E]{ts: v}
}

// ForEach calls fn for each element.
func (v RevVec[E]) ForEach(fn func(E)) {
	for i := v.Len(); i > 0; {
		i -= 1
		fn(v.vec[i])
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v RevVec[E]) ForEachWhile(fn func(E) bool) bool {
	for i := v.Len(); i > 0; {
		i -= 1
		if !fn(v.vec[i]) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (v RevVec[E]) Len() int {
	return v.vec.Len()
}

// Cap returns the storage capacity.
func (v RevVec[E]) Cap() int {
	return v.vec.Cap()
}

// Empty reports whether the container has no elements.
func (v RevVec[E]) Empty() bool {
	return v.vec.Empty()
}

// Get returns the indexed element in reverse view order, or none if out of range.
func (v RevVec[E]) Get(index int) Opt[E] {
	if index < 0 || index >= v.Len() {
		return None[E]()
	}
	return v.vec.Get(v.Len() - index - 1)
}

// IndexFunc returns the first matching index in reverse view order, or -1.
func (v RevVec[E]) IndexFunc(f func(E) bool) int {
	length := v.Len()
	for index := range length {
		if f(v.vec[length-1-index]) {
			return index
		}
	}
	return -1
}

// ContainsFunc reports whether any element matches f.
func (v RevVec[E]) ContainsFunc(f func(E) bool) bool {
	return v.vec.ContainsFunc(f)
}

// IsSortedFunc reports whether the reverse view is sorted according to cmp.
func (v RevVec[E]) IsSortedFunc(cmp func(a, b E) int) bool {
	for i := v.Len() - 1; i > 0; i-- {
		if cmp(v.vec[i], v.vec[i-1]) > 0 {
			return false
		}
	}
	return true
}

// BinarySearchFunc searches the reverse view, which must be sorted according to cmp.
// It returns the first matching index or the insertion index in view order.
func (v RevVec[E]) BinarySearchFunc(target E, cmp func(a, b E) int) (int, bool) {
	length := v.Len()
	index := sort.Search(length, func(i int) bool {
		return cmp(v.vec[length-1-i], target) >= 0
	})
	return index, index < length && cmp(v.vec[length-1-index], target) == 0
}

// First returns the first element in reverse order, or none if empty.
func (v RevVec[E]) First() Opt[E] {
	return v.vec.Last()
}

// Last returns the last element in reverse order, or none if empty.
func (v RevVec[E]) Last() Opt[E] {
	return v.vec.First()
}

// ToVec returns a new vector containing the elements in reverse view order; element copies are shallow.
func (v RevVec[E]) ToVec() Vec[E] {
	reversed := v.vec.Clone()
	reversed.Reverse()
	return reversed
}

// MarshalJSON encodes the elements in reverse order.
func (v RevVec[E]) MarshalJSON() ([]byte, error) {
	return v.ToVec().MarshalJSON()
}

// UnmarshalJSON reads elements in view order and replaces the backing vector.
func (v *RevVec[E]) UnmarshalJSON(data []byte) error {
	if v == nil {
		return _UnmarshalJSONNilPtrErr
	}
	var values Vec[E]
	if err := values.UnmarshalJSON(data); err != nil {
		return err
	}
	values.Reverse()
	v.vec = values
	return nil
}

// IdxVec traverses a shared vector as index-value pairs.
// Concurrent use is unsafe.
type IdxVec[E any] struct {
	vec Vec[E]
}

// ToIndexed returns an indexed traversal view sharing the backing array.
func (v Vec[E]) ToIndexed() IdxVec[E] {
	return IdxVec[E]{vec: v}
}

// Iter returns an iterator over the shared source.
func (v IdxVec[E]) Iter() Iter[KV[int, E]] {
	return Iter[KV[int, E]]{ts: v}
}

// ForEach calls fn for each element.
func (v IdxVec[E]) ForEach(fn func(KV[int, E])) {
	for i, e := range v.vec {
		fn(KV_(i, e))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v IdxVec[E]) ForEachWhile(fn func(KV[int, E]) bool) bool {
	for i, e := range v.vec {
		if !fn(KV_(i, e)) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (v IdxVec[E]) Len() int {
	return v.vec.Len()
}

// Cap returns the storage capacity.
func (v IdxVec[E]) Cap() int {
	return v.vec.Cap()
}

// Empty reports whether the container has no elements.
func (v IdxVec[E]) Empty() bool {
	return v.vec.Empty()
}

// MarshalJSON encodes nil vectors as empty slices and byte vectors as base64 strings.
func (v Vec[E]) MarshalJSON() ([]byte, error) {
	if v == nil {
		v = Vec[E]{}
	}
	return json.Marshal([]E(v))
}

// UnmarshalJSON decodes a slice, using base64 strings for byte vectors.
func (v *Vec[E]) UnmarshalJSON(data []byte) error {
	if v == nil {
		return _UnmarshalJSONNilPtrErr
	}
	if _, isByteVector := any(v).(*Vec[byte]); isByteVector {
		trimmed := bytes.TrimLeft(data, " \t\r\n")
		if len(trimmed) > 0 && trimmed[0] == '[' {
			return _VecByteArrayErr
		}
	}
	return json.Unmarshal(data, (*[]E)(v))
}

// D returns the shared mutable slice; it remains shared until either side reallocates.
// Synchronize concurrent access.
func (v Vec[E]) D() []E {
	return v
}
