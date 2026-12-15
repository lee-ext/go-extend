package ext

// VecM2 traverses two shared vectors together, stopping at the shorter length.
// Concurrent use is unsafe.
type VecM2[E0, E1 any] T2[Vec[E0], Vec[E1]]

// VecM3 traverses three shared vectors together, stopping at the shortest length.
// Concurrent use is unsafe.
type VecM3[E0, E1, E2 any] T3[Vec[E0], Vec[E1], Vec[E2]]

// VecM2_ wraps two vectors without copying their backing arrays.
func VecM2_[E0, E1 any](vec0 Vec[E0], vec1 Vec[E1]) VecM2[E0, E1] {
	return VecM2[E0, E1]{vec0, vec1}
}

// Iter returns an iterator over the shared source.
func (m VecM2[E0, E1]) Iter() Iter[T2[E0, E1]] {
	return Iter[T2[E0, E1]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM2[E0, E1]) ForEach(fn func(T2[E0, E1])) {
	for i := range m.Len() {
		fn(T2_(m.V0[i], m.V1[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM2[E0, E1]) ForEachWhile(fn func(T2[E0, E1]) bool) bool {
	for i := range m.Len() {
		if !fn(T2_(m.V0[i], m.V1[i])) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (m VecM2[E0, E1]) Len() int {
	return min(m.V0.Len(), m.V1.Len())
}

// Empty reports whether the container has no elements.
func (m VecM2[E0, E1]) Empty() bool {
	return m.Len() == 0
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM2[E0, E1]) ToVec() Vec[T2[E0, E1]] {
	length := m.Len()
	rs := make(Vec[T2[E0, E1]], length)
	for i := range length {
		rs[i] = T2_(m.V0[i], m.V1[i])
	}
	return rs
}

// VecM3_ wraps three vectors without copying their backing arrays.
func VecM3_[E0, E1, E2 any](vec0 Vec[E0], vec1 Vec[E1], vec2 Vec[E2]) VecM3[E0, E1, E2] {
	return VecM3[E0, E1, E2]{vec0, vec1, vec2}
}

// Iter returns an iterator over the shared source.
func (m VecM3[E0, E1, E2]) Iter() Iter[T3[E0, E1, E2]] {
	return Iter[T3[E0, E1, E2]]{ts: m}
}

// ForEach calls fn for each element.
func (m VecM3[E0, E1, E2]) ForEach(fn func(T3[E0, E1, E2])) {
	for i := range m.Len() {
		fn(T3_(m.V0[i], m.V1[i], m.V2[i]))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (m VecM3[E0, E1, E2]) ForEachWhile(fn func(T3[E0, E1, E2]) bool) bool {
	for i := range m.Len() {
		if !fn(T3_(m.V0[i], m.V1[i], m.V2[i])) {
			return false
		}
	}
	return true
}

// Len returns the number of elements.
func (m VecM3[E0, E1, E2]) Len() int {
	return min(m.V0.Len(), m.V1.Len(), m.V2.Len())
}

// Empty reports whether the container has no elements.
func (m VecM3[E0, E1, E2]) Empty() bool {
	return m.Len() == 0
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (m VecM3[E0, E1, E2]) ToVec() Vec[T3[E0, E1, E2]] {
	length := m.Len()
	rs := make(Vec[T3[E0, E1, E2]], length)
	for i := range length {
		rs[i] = T3_(m.V0[i], m.V1[i], m.V2[i])
	}
	return rs
}
