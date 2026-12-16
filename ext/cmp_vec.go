package ext

import (
	"cmp"
	"iter"
	"slices"
)

// CmpVec is a slice-backed vector of ordered elements. Copies share the backing array.
// Concurrent use is unsafe.
type CmpVec[E cmp.Ordered] []E

// CmpVec_ creates an empty CmpVec with the specified capacity.
func CmpVec_[E cmp.Ordered](capacity int) CmpVec[E] {
	return make(CmpVec[E], 0, capacity)
}

// CmpVecInit allocates length elements and optionally initializes them with initFn.
func CmpVecInit[E cmp.Ordered](length int, initFn ...func(int) E) CmpVec[E] {
	vec := make(CmpVec[E], length)
	if len(initFn) > 0 && initFn[0] != nil {
		fn := initFn[0]
		for i := range length {
			vec[i] = fn(i)
		}
	}
	return vec
}

// CmpVecOf wraps es without copying. A spread slice remains shared until reallocation;
// synchronize concurrent access.
func CmpVecOf[E cmp.Ordered](es ...E) CmpVec[E] {
	return es
}

// Iter returns an iterator over the shared source.
func (v CmpVec[E]) Iter() Iter[E] {
	return Iter[E]{ts: v}
}

// ForEach calls fn for each element.
func (v CmpVec[E]) ForEach(fn func(E)) {
	for _, e := range v {
		fn(e)
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (v CmpVec[E]) ForEachWhile(fn func(E) bool) bool {
	for _, e := range v {
		if !fn(e) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (v CmpVec[E]) Len() int {
	return len(v)
}

// Empty reports whether the container has no elements.
func (v CmpVec[E]) Empty() bool {
	return len(v) == 0
}

// AppendSelf adds an element and returns the updated container.
func (v CmpVec[E]) AppendSelf(element E) CmpVec[E] {
	return append(v, element)
}

// Cap returns the storage capacity.
func (v CmpVec[E]) Cap() int {
	return cap(v)
}

// Get returns the indexed element, or none if out of range.
func (v CmpVec[E]) Get(index int) Opt[E] {
	if index >= 0 && index < v.Len() {
		return Some(v[index])
	}
	return None[E]()
}

// First returns the first element, or none if empty.
func (v CmpVec[E]) First() Opt[E] {
	if v.Empty() {
		return None[E]()
	}
	return Some(v[0])
}

// Last returns the last element, or none if empty.
func (v CmpVec[E]) Last() Opt[E] {
	if v.Empty() {
		return None[E]()
	}
	return Some(v[v.Len()-1])
}

// Pop removes and returns the last element, or none if empty.
func (v *CmpVec[E]) Pop() Opt[E] {
	return (*Vec[E])(v).Pop()
}

// Append appends an element, growing storage if needed.
func (v *CmpVec[E]) Append(element E) {
	*v = append(*v, element)
}

// Appends appends the supplied elements.
func (v *CmpVec[E]) Appends(elements ...E) {
	*v = append(*v, elements...)
}

// Clear removes all elements.
func (v *CmpVec[E]) Clear() {
	clear(*v)
	*v = (*v)[:0]
}

// Insert inserts elements at index.
func (v *CmpVec[E]) Insert(index int, elements ...E) {
	*v = slices.Insert(*v, index, elements...)
}

// Replace replaces elements in the half-open range [start, end).
func (v *CmpVec[E]) Replace(start, end int, elements ...E) {
	*v = slices.Replace(*v, start, end, elements...)
}

// Repeat replaces the slice with count repetitions of its elements.
func (v *CmpVec[E]) Repeat(count int) {
	*v = slices.Repeat(*v, count)
}

// RemoveAt removes the element at index.
func (v *CmpVec[E]) RemoveAt(index int) {
	*v = slices.Delete(*v, index, index+1)
}

// RemoveRange removes elements in the half-open range [start, end).
func (v *CmpVec[E]) RemoveRange(start, end int) {
	*v = slices.Delete(*v, start, end)
}

// Remove deletes the first occurrence of target and reports whether an element was removed.
func (v *CmpVec[E]) Remove(target E) bool {
	index := slices.Index(*v, target)
	if index < 0 {
		return false
	}
	*v = slices.Delete(*v, index, index+1)
	return true
}

// DeleteAll removes all occurrences of target in place.
func (v *CmpVec[E]) DeleteAll(target E) {
	*v = slices.DeleteFunc(*v, func(e E) bool { return e == target })
}

// DeleteFunc removes all elements for which fn returns true.
func (v *CmpVec[E]) DeleteFunc(fn func(E) bool) {
	*v = slices.DeleteFunc(*v, fn)
}

// SwapRemove removes and returns the element at index in O(1) time by moving the last element
// into its slot, or returns none if index is out of range.
func (v *CmpVec[E]) SwapRemove(index int) Opt[E] {
	return (*Vec[E])(v).SwapRemove(index)
}

// Grow reserves capacity for at least n additional elements.
func (v *CmpVec[E]) Grow(n int) {
	*v = slices.Grow(*v, n)
}

// Clip limits capacity to length while retaining the shared backing array.
func (v *CmpVec[E]) Clip() {
	*v = slices.Clip(*v)
}

// Clone returns an independent shallow copy.
func (v CmpVec[E]) Clone() CmpVec[E] {
	return slices.Clone(v)
}

// Reverse reverses elements in place.
func (v CmpVec[E]) Reverse() {
	slices.Reverse(v)
}

// Shuffle shuffles elements uniformly in place.
func (v CmpVec[E]) Shuffle() {
	Vec[E](v).Shuffle()
}

// CompactFunc removes consecutive elements considered equal by eq.
func (v *CmpVec[E]) CompactFunc(eq func(E, E) bool) {
	*v = slices.CompactFunc(*v, eq)
}

// EqualFunc reports whether v and other have equal lengths and elements equal under eq.
func (v CmpVec[E]) EqualFunc(other CmpVec[E], eq func(E, E) bool) bool {
	return slices.EqualFunc(v, other, eq)
}

// IndexFunc returns the first index matching f, or -1.
func (v CmpVec[E]) IndexFunc(f func(E) bool) int {
	return slices.IndexFunc(v, f)
}

// LastIndexFunc returns the last index matching f, or -1.
func (v CmpVec[E]) LastIndexFunc(f func(E) bool) int {
	return Vec[E](v).LastIndexFunc(f)
}

// ToSeq returns a standard Go iterator over elements of v.
func (v CmpVec[E]) ToSeq() iter.Seq[E] {
	return slices.Values(v)
}

// ToSeq2 returns a standard Go iterator over index-element pairs of v.
func (v CmpVec[E]) ToSeq2() iter.Seq2[int, E] {
	return slices.All(v)
}

// ContainsFunc reports whether any element matches f.
func (v CmpVec[E]) ContainsFunc(f func(E) bool) bool {
	return slices.ContainsFunc(v, f)
}

// SortFunc sorts elements in place using cmpFn.
func (v CmpVec[E]) SortFunc(cmpFn func(a, b E) int) {
	slices.SortFunc(v, cmpFn)
}

// SortStableFunc sorts elements stably in place using cmpFn.
func (v CmpVec[E]) SortStableFunc(cmpFn func(a, b E) int) {
	slices.SortStableFunc(v, cmpFn)
}

// IsSortedFunc reports whether elements are sorted using cmpFn.
func (v CmpVec[E]) IsSortedFunc(cmpFn func(a, b E) int) bool {
	return slices.IsSortedFunc(v, cmpFn)
}

// BinarySearchFunc searches elements sorted according to cmpFn.
func (v CmpVec[E]) BinarySearchFunc(target E, cmpFn func(a, b E) int) (int, bool) {
	return slices.BinarySearchFunc(v, target, cmpFn)
}

// MaxFunc returns the largest element according to cmpFn and panics if empty.
func (v CmpVec[E]) MaxFunc(cmpFn func(a, b E) int) E {
	return slices.MaxFunc(v, cmpFn)
}

// MinFunc returns the smallest element according to cmpFn and panics if empty.
func (v CmpVec[E]) MinFunc(cmpFn func(a, b E) int) E {
	return slices.MinFunc(v, cmpFn)
}

// Compact removes consecutive duplicate elements.
func (v *CmpVec[E]) Compact() {
	*v = slices.Compact(*v)
}

// Unique removes duplicate elements in place while preserving first-occurrence order.
func (v *CmpVec[E]) Unique() {
	if len(*v) < 2 {
		return
	}
	seen := Set_[E](len(*v))
	write := 0
	for _, e := range *v {
		if !seen.Contains(e) {
			seen[e] = Unit{}
			(*v)[write] = e
			write++
		}
	}
	clear((*v)[write:])
	*v = (*v)[:write]
}

// Equal reports whether v and other contain the exact same elements in order.
func (v CmpVec[E]) Equal(other CmpVec[E]) bool {
	return slices.Equal(v, other)
}

// Compare lexicographically compares v and other.
func (v CmpVec[E]) Compare(other CmpVec[E]) int {
	return slices.Compare(v, other)
}

// Index returns the first matching index, or -1.
func (v CmpVec[E]) Index(e E) int {
	return slices.Index(v, e)
}

// LastIndex returns the last matching index, or -1.
func (v CmpVec[E]) LastIndex(e E) int {
	for i := len(v) - 1; i >= 0; i-- {
		if v[i] == e {
			return i
		}
	}
	return -1
}

// Contains reports whether the element is present.
func (v CmpVec[E]) Contains(e E) bool {
	return slices.Contains(v, e)
}

// Sort sorts elements in ascending order in place.
func (v CmpVec[E]) Sort() {
	slices.Sort(v)
}

// SortDesc sorts elements in descending order in place.
func (v CmpVec[E]) SortDesc() {
	slices.SortFunc(v, func(a, b E) int { return cmp.Compare(b, a) })
}

// IsSorted reports whether elements are sorted in ascending order.
func (v CmpVec[E]) IsSorted() bool {
	return slices.IsSorted(v)
}

// IsSortedDesc reports whether elements are sorted in descending order.
func (v CmpVec[E]) IsSortedDesc() bool {
	return slices.IsSortedFunc(v, func(a, b E) int { return cmp.Compare(b, a) })
}

// BinarySearch searches sorted elements and returns the index and whether a match exists.
func (v CmpVec[E]) BinarySearch(target E) (int, bool) {
	return slices.BinarySearch(v, target)
}

// Max returns the largest element and panics if empty.
func (v CmpVec[E]) Max() E {
	return slices.Max(v)
}

// Min returns the smallest element and panics if empty.
func (v CmpVec[E]) Min() E {
	return slices.Min(v)
}

// MaxOpt returns the largest element, or none if empty.
func (v CmpVec[E]) MaxOpt() Opt[E] {
	if len(v) == 0 {
		return None[E]()
	}
	return Some(slices.Max(v))
}

// MinOpt returns the smallest element, or none if empty.
func (v CmpVec[E]) MinOpt() Opt[E] {
	if len(v) == 0 {
		return None[E]()
	}
	return Some(slices.Min(v))
}

// MinMax returns the smallest and largest elements in a single pass, or none if empty.
func (v CmpVec[E]) MinMax() Opt[T2[E, E]] {
	if len(v) == 0 {
		return None[T2[E, E]]()
	}
	minVal, maxVal := v[0], v[0]
	for _, e := range v[1:] {
		if cmp.Less(e, minVal) {
			minVal = e
		} else if cmp.Less(maxVal, e) {
			maxVal = e
		}
	}
	return Some(T2_(minVal, maxVal))
}

// ToVec returns a shared Vec view over the same backing array.
// Synchronize concurrent mutation while storage is shared.
func (v CmpVec[E]) ToVec() Vec[E] {
	return Vec[E](v)
}

// ToSet returns a new set containing the unique elements of v.
func (v CmpVec[E]) ToSet() Set[E] {
	return SetOf(v...)
}

// ToReverse returns a reverse traversal view sharing the backing array.
func (v CmpVec[E]) ToReverse() RevVec[E] {
	return RevVec[E]{vec: Vec[E](v)}
}

// ToIndexed returns an indexed traversal view sharing the backing array.
func (v CmpVec[E]) ToIndexed() IdxVec[E] {
	return IdxVec[E]{vec: Vec[E](v)}
}

// MarshalJSON encodes nil vectors as empty slices and byte vectors as base64 strings.
func (v CmpVec[E]) MarshalJSON() ([]byte, error) {
	return Vec[E](v).MarshalJSON()
}

// UnmarshalJSON decodes a slice, using base64 strings for byte vectors.
func (v *CmpVec[E]) UnmarshalJSON(data []byte) error {
	return (*Vec[E])(v).UnmarshalJSON(data)
}

// D returns the shared mutable slice; it remains shared until either side reallocates.
// Synchronize concurrent access.
func (v CmpVec[E]) D() []E {
	return v
}
