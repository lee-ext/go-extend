package ext

import (
	"encoding/json/v2"
	"fmt"
	"maps"
)

// Set is a map-backed set. Copies share the map.
// Concurrent use is unsafe.
type Set[E comparable] map[E]Unit

// Set_ constructs a Set value.
func Set_[E comparable](capacity int) Set[E] {
	return make(Set[E], capacity)
}

// SetOf constructs a container from the supplied elements.
func SetOf[E comparable](es ...E) Set[E] {
	s := make(map[E]Unit, len(es))
	for _, e := range es {
		s[e] = Unit{}
	}
	return s
}

// Iter returns an iterator over the shared source.
func (s Set[E]) Iter() Iter[E] {
	return Iter[E]{ts: s}
}

// ForEach calls fn for each element.
func (s Set[E]) ForEach(fn func(E)) {
	for e := range s {
		fn(e)
	}
}

// ForEachWhile calls fn until it returns false or traversal ends.
func (s Set[E]) ForEachWhile(fn func(E) bool) {
	for e := range s {
		if !fn(e) {
			return
		}
	}
}

// Len returns the number of elements.
func (s Set[E]) Len() int {
	return len(s)
}

// Empty reports whether the container has no elements.
func (s Set[E]) Empty() bool {
	return len(s) == 0
}

// Insert adds an element to the set.
func (s Set[E]) Insert(element E) {
	s[element] = Unit{}
}

// Remove removes an element from the set.
func (s Set[E]) Remove(element E) {
	delete(s, element)
}

// Contains reports whether the element is present.
func (s Set[E]) Contains(element E) bool {
	_, ok := s[element]
	return ok
}

// Or returns a new set containing the union.
func (s Set[E]) Or(other Set[E]) Set[E] {
	s0, s1 := s, other
	// Select a larger Set[E] as a baseline
	if s0.Len() < s1.Len() {
		s0, s1 = s1, s0
	}
	s_ := s0.clone()
	for e := range s1 {
		s_[e] = Unit{}
	}
	return s_
}

// And returns a new set containing the intersection.
func (s Set[E]) And(other Set[E]) Set[E] {
	s0, s1 := s, other
	// Choose a smaller Set[E] as the baseline for iteration
	if s0.Len() < s1.Len() {
		s0, s1 = s1, s0
	}
	s_ := Set_[E]((s1.Len() + 1) / 2)
	for e := range s1 {
		if s0.Contains(e) {
			s_[e] = Unit{}
		}
	}
	return s_
}

// Sub returns a new set containing elements absent from other.
func (s Set[E]) Sub(other Set[E]) Set[E] {
	if s.Len() < other.Len()*2 {
		// When the Set[E] is small, check them one by one
		s_ := Set_[E]((s.Len() + 1) / 2)
		for e := range s {
			if !other.Contains(e) {
				s_[e] = Unit{}
			}
		}
		return s_
	}
	// Clone the current Set[E] and remove elements from another Set[E]
	s_ := s.clone()
	for e := range other {
		s_.Remove(e)
	}
	return s_
}

// Xor returns a new set containing the symmetric difference.
func (s Set[E]) Xor(other Set[E]) Set[E] {
	s0, s1 := s, other
	// Select a larger Set[E] as a baseline
	if s0.Len() < s1.Len() {
		s0, s1 = s1, s0
	}
	s_ := s0.clone()
	for e := range s1 {
		if s_.Contains(e) {
			s_.Remove(e)
		} else {
			s_[e] = Unit{}
		}
	}
	return s_
}

// ToVec returns a new vector containing the elements; element copies are shallow.
func (s Set[E]) ToVec() Vec[E] {
	v := Vec_[E](len(s))
	for e := range s {
		v.Append(e)
	}
	return v
}

func (s Set[E]) clone() Set[E] {
	if s == nil {
		return Set_[E](0)
	}
	return maps.Clone(s)
}

// Clear removes all elements.
func (s Set[E]) Clear() {
	clear(s)
}

// AppendSelf adds an element and returns the updated container.
func (s Set[E]) AppendSelf(element E) Set[E] {
	s[element] = Unit{}
	return s
}

// String returns a textual representation.
func (s Set[E]) String() string {
	return fmt.Sprintf("set%v", s.ToVec())
}

// MarshalJSON encodes the value as JSON.
func (s Set[E]) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.ToVec())
}

// UnmarshalJSON decodes JSON into the receiver.
func (s *Set[E]) UnmarshalJSON(data []byte) error {
	vec := Vec[E]{}
	err := json.Unmarshal(data, &vec)
	if err == nil {
		*s = SetOf[E](vec...)
	}
	return err
}
