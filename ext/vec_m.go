package ext

import "iter"

// VecM2 traverses two shared vectors together, stopping at the shorter length.
// Concurrent use is unsafe.
type VecM2[E0, E1 any] T2[Vec[E0], Vec[E1]]

// VecM3 traverses three shared vectors together, stopping at the shortest length.
// Concurrent use is unsafe.
type VecM3[E0, E1, E2 any] T3[Vec[E0], Vec[E1], Vec[E2]]

// VecM4 traverses four shared vectors together, stopping at the shortest length.
// Concurrent use is unsafe.
type VecM4[E0, E1, E2, E3 any] T4[Vec[E0], Vec[E1], Vec[E2], Vec[E3]]

// VecM5 traverses five shared vectors together, stopping at the shortest length.
// Concurrent use is unsafe.
type VecM5[E0, E1, E2, E3, E4 any] T5[Vec[E0], Vec[E1], Vec[E2], Vec[E3], Vec[E4]]

// VecM2_ wraps two vectors without copying their backing arrays.
func VecM2_[E0, E1 any](vec0 Vec[E0], vec1 Vec[E1]) VecM2[E0, E1] {
	return VecM2[E0, E1]{vec0, vec1}
}

// D returns the underlying shared vectors.
func (m VecM2[E0, E1]) D() (Vec[E0], Vec[E1]) {
	return m.V0, m.V1
}

// Iter returns an iterator over the shared source.
func (m VecM2[E0, E1]) Iter() Iter[T2[E0, E1]] {
	return Iter[T2[E0, E1]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM2[E0, E1]) ForEach(fn func(T2[E0, E1])) {
	length := m.Len()
	if length == 0 {
		return
	}
	v0, v1 := m.V0[:length], m.V1[:length]
	for i := range length {
		fn(T2_(v0[i], v1[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM2[E0, E1]) ForEachWhile(fn func(T2[E0, E1]) bool) bool {
	length := m.Len()
	if length == 0 {
		return true
	}
	v0, v1 := m.V0[:length], m.V1[:length]
	for i := range length {
		if !fn(T2_(v0[i], v1[i])) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over zipped element tuples.
func (m VecM2[E0, E1]) ToSeq() iter.Seq[T2[E0, E1]] {
	return func(yield func(T2[E0, E1]) bool) {
		m.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over index and zipped tuple pairs.
func (m VecM2[E0, E1]) ToSeq2() iter.Seq2[int, T2[E0, E1]] {
	return func(yield func(int, T2[E0, E1]) bool) {
		length := m.Len()
		if length == 0 {
			return
		}
		v0, v1 := m.V0[:length], m.V1[:length]
		for i := range length {
			if !yield(i, T2_(v0[i], v1[i])) {
				return
			}
		}
	}
}

// Len returns the number of elements.
func (m VecM2[E0, E1]) Len() int {
	return min(len(m.V0), len(m.V1))
}

// Empty reports whether the container has no elements.
func (m VecM2[E0, E1]) Empty() bool {
	return m.Len() == 0
}

// Get returns the zipped tuple at index, or none if out of range.
func (m VecM2[E0, E1]) Get(index int) Opt[T2[E0, E1]] {
	if index >= 0 && index < m.Len() {
		return Some(T2_(m.V0[index], m.V1[index]))
	}
	return None[T2[E0, E1]]()
}

// First returns the first zipped tuple, or none if empty.
func (m VecM2[E0, E1]) First() Opt[T2[E0, E1]] {
	return m.Get(0)
}

// Last returns the last zipped tuple, or none if empty.
func (m VecM2[E0, E1]) Last() Opt[T2[E0, E1]] {
	return m.Get(m.Len() - 1)
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM2[E0, E1]) ToVec() Vec[T2[E0, E1]] {
	length := m.Len()
	if length == 0 {
		return Vec[T2[E0, E1]]{}
	}
	rs := make(Vec[T2[E0, E1]], length)
	v0, v1 := m.V0[:length], m.V1[:length]
	for i := range length {
		rs[i] = T2_(v0[i], v1[i])
	}
	return rs
}

// VecM3_ wraps three vectors without copying their backing arrays.
func VecM3_[E0, E1, E2 any](vec0 Vec[E0], vec1 Vec[E1], vec2 Vec[E2]) VecM3[E0, E1, E2] {
	return VecM3[E0, E1, E2]{vec0, vec1, vec2}
}

// D returns the underlying shared vectors.
func (m VecM3[E0, E1, E2]) D() (Vec[E0], Vec[E1], Vec[E2]) {
	return m.V0, m.V1, m.V2
}

// Iter returns an iterator over the shared source.
func (m VecM3[E0, E1, E2]) Iter() Iter[T3[E0, E1, E2]] {
	return Iter[T3[E0, E1, E2]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM3[E0, E1, E2]) ForEach(fn func(T3[E0, E1, E2])) {
	length := m.Len()
	if length == 0 {
		return
	}
	v0, v1, v2 := m.V0[:length], m.V1[:length], m.V2[:length]
	for i := range length {
		fn(T3_(v0[i], v1[i], v2[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM3[E0, E1, E2]) ForEachWhile(fn func(T3[E0, E1, E2]) bool) bool {
	length := m.Len()
	if length == 0 {
		return true
	}
	v0, v1, v2 := m.V0[:length], m.V1[:length], m.V2[:length]
	for i := range length {
		if !fn(T3_(v0[i], v1[i], v2[i])) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over zipped element tuples.
func (m VecM3[E0, E1, E2]) ToSeq() iter.Seq[T3[E0, E1, E2]] {
	return func(yield func(T3[E0, E1, E2]) bool) {
		m.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over index and zipped tuple pairs.
func (m VecM3[E0, E1, E2]) ToSeq2() iter.Seq2[int, T3[E0, E1, E2]] {
	return func(yield func(int, T3[E0, E1, E2]) bool) {
		length := m.Len()
		if length == 0 {
			return
		}
		v0, v1, v2 := m.V0[:length], m.V1[:length], m.V2[:length]
		for i := range length {
			if !yield(i, T3_(v0[i], v1[i], v2[i])) {
				return
			}
		}
	}
}

// Len returns the number of elements.
func (m VecM3[E0, E1, E2]) Len() int {
	return min(len(m.V0), len(m.V1), len(m.V2))
}

// Empty reports whether the container has no elements.
func (m VecM3[E0, E1, E2]) Empty() bool {
	return m.Len() == 0
}

// Get returns the zipped tuple at index, or none if out of range.
func (m VecM3[E0, E1, E2]) Get(index int) Opt[T3[E0, E1, E2]] {
	if index >= 0 && index < m.Len() {
		return Some(T3_(m.V0[index], m.V1[index], m.V2[index]))
	}
	return None[T3[E0, E1, E2]]()
}

// First returns the first zipped tuple, or none if empty.
func (m VecM3[E0, E1, E2]) First() Opt[T3[E0, E1, E2]] {
	return m.Get(0)
}

// Last returns the last zipped tuple, or none if empty.
func (m VecM3[E0, E1, E2]) Last() Opt[T3[E0, E1, E2]] {
	return m.Get(m.Len() - 1)
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM3[E0, E1, E2]) ToVec() Vec[T3[E0, E1, E2]] {
	length := m.Len()
	if length == 0 {
		return Vec[T3[E0, E1, E2]]{}
	}
	rs := make(Vec[T3[E0, E1, E2]], length)
	v0, v1, v2 := m.V0[:length], m.V1[:length], m.V2[:length]
	for i := range length {
		rs[i] = T3_(v0[i], v1[i], v2[i])
	}
	return rs
}

// VecM4_ wraps four vectors without copying their backing arrays.
func VecM4_[E0, E1, E2, E3 any](vec0 Vec[E0], vec1 Vec[E1], vec2 Vec[E2], vec3 Vec[E3]) VecM4[E0, E1, E2, E3] {
	return VecM4[E0, E1, E2, E3]{vec0, vec1, vec2, vec3}
}

// D returns the underlying shared vectors.
func (m VecM4[E0, E1, E2, E3]) D() (Vec[E0], Vec[E1], Vec[E2], Vec[E3]) {
	return m.V0, m.V1, m.V2, m.V3
}

// Iter returns an iterator over the shared source.
func (m VecM4[E0, E1, E2, E3]) Iter() Iter[T4[E0, E1, E2, E3]] {
	return Iter[T4[E0, E1, E2, E3]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM4[E0, E1, E2, E3]) ForEach(fn func(T4[E0, E1, E2, E3])) {
	length := m.Len()
	if length == 0 {
		return
	}
	v0, v1, v2, v3 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length]
	for i := range length {
		fn(T4_(v0[i], v1[i], v2[i], v3[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM4[E0, E1, E2, E3]) ForEachWhile(fn func(T4[E0, E1, E2, E3]) bool) bool {
	length := m.Len()
	if length == 0 {
		return true
	}
	v0, v1, v2, v3 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length]
	for i := range length {
		if !fn(T4_(v0[i], v1[i], v2[i], v3[i])) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over zipped element tuples.
func (m VecM4[E0, E1, E2, E3]) ToSeq() iter.Seq[T4[E0, E1, E2, E3]] {
	return func(yield func(T4[E0, E1, E2, E3]) bool) {
		m.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over index and zipped tuple pairs.
func (m VecM4[E0, E1, E2, E3]) ToSeq2() iter.Seq2[int, T4[E0, E1, E2, E3]] {
	return func(yield func(int, T4[E0, E1, E2, E3]) bool) {
		length := m.Len()
		if length == 0 {
			return
		}
		v0, v1, v2, v3 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length]
		for i := range length {
			if !yield(i, T4_(v0[i], v1[i], v2[i], v3[i])) {
				return
			}
		}
	}
}

// Len returns the number of elements.
func (m VecM4[E0, E1, E2, E3]) Len() int {
	return min(len(m.V0), len(m.V1), len(m.V2), len(m.V3))
}

// Empty reports whether the container has no elements.
func (m VecM4[E0, E1, E2, E3]) Empty() bool {
	return m.Len() == 0
}

// Get returns the zipped tuple at index, or none if out of range.
func (m VecM4[E0, E1, E2, E3]) Get(index int) Opt[T4[E0, E1, E2, E3]] {
	if index >= 0 && index < m.Len() {
		return Some(T4_(m.V0[index], m.V1[index], m.V2[index], m.V3[index]))
	}
	return None[T4[E0, E1, E2, E3]]()
}

// First returns the first zipped tuple, or none if empty.
func (m VecM4[E0, E1, E2, E3]) First() Opt[T4[E0, E1, E2, E3]] {
	return m.Get(0)
}

// Last returns the last zipped tuple, or none if empty.
func (m VecM4[E0, E1, E2, E3]) Last() Opt[T4[E0, E1, E2, E3]] {
	return m.Get(m.Len() - 1)
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM4[E0, E1, E2, E3]) ToVec() Vec[T4[E0, E1, E2, E3]] {
	length := m.Len()
	if length == 0 {
		return Vec[T4[E0, E1, E2, E3]]{}
	}
	rs := make(Vec[T4[E0, E1, E2, E3]], length)
	v0, v1, v2, v3 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length]
	for i := range length {
		rs[i] = T4_(v0[i], v1[i], v2[i], v3[i])
	}
	return rs
}

// VecM5_ wraps five vectors without copying their backing arrays.
func VecM5_[E0, E1, E2, E3, E4 any](vec0 Vec[E0], vec1 Vec[E1], vec2 Vec[E2], vec3 Vec[E3], vec4 Vec[E4]) VecM5[E0, E1, E2, E3, E4] {
	return VecM5[E0, E1, E2, E3, E4]{vec0, vec1, vec2, vec3, vec4}
}

// D returns the underlying shared vectors.
func (m VecM5[E0, E1, E2, E3, E4]) D() (Vec[E0], Vec[E1], Vec[E2], Vec[E3], Vec[E4]) {
	return m.V0, m.V1, m.V2, m.V3, m.V4
}

// Iter returns an iterator over the shared source.
func (m VecM5[E0, E1, E2, E3, E4]) Iter() Iter[T5[E0, E1, E2, E3, E4]] {
	return Iter[T5[E0, E1, E2, E3, E4]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM5[E0, E1, E2, E3, E4]) ForEach(fn func(T5[E0, E1, E2, E3, E4])) {
	length := m.Len()
	if length == 0 {
		return
	}
	v0, v1, v2, v3, v4 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length], m.V4[:length]
	for i := range length {
		fn(T5_(v0[i], v1[i], v2[i], v3[i], v4[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM5[E0, E1, E2, E3, E4]) ForEachWhile(fn func(T5[E0, E1, E2, E3, E4]) bool) bool {
	length := m.Len()
	if length == 0 {
		return true
	}
	v0, v1, v2, v3, v4 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length], m.V4[:length]
	for i := range length {
		if !fn(T5_(v0[i], v1[i], v2[i], v3[i], v4[i])) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over zipped element tuples.
func (m VecM5[E0, E1, E2, E3, E4]) ToSeq() iter.Seq[T5[E0, E1, E2, E3, E4]] {
	return func(yield func(T5[E0, E1, E2, E3, E4]) bool) {
		m.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over index and zipped tuple pairs.
func (m VecM5[E0, E1, E2, E3, E4]) ToSeq2() iter.Seq2[int, T5[E0, E1, E2, E3, E4]] {
	return func(yield func(int, T5[E0, E1, E2, E3, E4]) bool) {
		length := m.Len()
		if length == 0 {
			return
		}
		v0, v1, v2, v3, v4 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length], m.V4[:length]
		for i := range length {
			if !yield(i, T5_(v0[i], v1[i], v2[i], v3[i], v4[i])) {
				return
			}
		}
	}
}

// Len returns the number of elements.
func (m VecM5[E0, E1, E2, E3, E4]) Len() int {
	return min(len(m.V0), len(m.V1), len(m.V2), len(m.V3), len(m.V4))
}

// Empty reports whether the container has no elements.
func (m VecM5[E0, E1, E2, E3, E4]) Empty() bool {
	return m.Len() == 0
}

// Get returns the zipped tuple at index, or none if out of range.
func (m VecM5[E0, E1, E2, E3, E4]) Get(index int) Opt[T5[E0, E1, E2, E3, E4]] {
	if index >= 0 && index < m.Len() {
		return Some(T5_(m.V0[index], m.V1[index], m.V2[index], m.V3[index], m.V4[index]))
	}
	return None[T5[E0, E1, E2, E3, E4]]()
}

// First returns the first zipped tuple, or none if empty.
func (m VecM5[E0, E1, E2, E3, E4]) First() Opt[T5[E0, E1, E2, E3, E4]] {
	return m.Get(0)
}

// Last returns the last zipped tuple, or none if empty.
func (m VecM5[E0, E1, E2, E3, E4]) Last() Opt[T5[E0, E1, E2, E3, E4]] {
	return m.Get(m.Len() - 1)
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM5[E0, E1, E2, E3, E4]) ToVec() Vec[T5[E0, E1, E2, E3, E4]] {
	length := m.Len()
	if length == 0 {
		return Vec[T5[E0, E1, E2, E3, E4]]{}
	}
	rs := make(Vec[T5[E0, E1, E2, E3, E4]], length)
	v0, v1, v2, v3, v4 := m.V0[:length], m.V1[:length], m.V2[:length], m.V3[:length], m.V4[:length]
	for i := range length {
		rs[i] = T5_(v0[i], v1[i], v2[i], v3[i], v4[i])
	}
	return rs
}
