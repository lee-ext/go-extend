package ext

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"strings"
)

// Set is a map-backed set. Use Set_ or SetOf to initialize before mutating.
// Copies share the underlying map. Concurrent use is unsafe.
type Set[E comparable] map[E]Unit

// Set_ creates an empty Set with the specified capacity.
func Set_[E comparable](capacity int) Set[E] {
	return make(Set[E], capacity)
}

// SetOf constructs a Set from the supplied elements.
func SetOf[E comparable](es ...E) Set[E] {
	s := Set_[E](len(es))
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

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (s Set[E]) ForEachWhile(fn func(E) bool) bool {
	for e := range s {
		if !fn(e) {
			return false
		}
	}
	return true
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

// Inserts adds all supplied elements to the set.
func (s Set[E]) Inserts(elements ...E) {
	for _, element := range elements {
		s[element] = Unit{}
	}
}

// Remove removes an element from the set.
func (s Set[E]) Remove(element E) {
	delete(s, element)
}

// Removes removes all supplied elements from the set.
func (s Set[E]) Removes(elements ...E) {
	for _, element := range elements {
		delete(s, element)
	}
}

// Contains reports whether the element is present.
func (s Set[E]) Contains(element E) bool {
	_, ok := s[element]
	return ok
}

// ContainsAll reports whether all supplied elements are present.
func (s Set[E]) ContainsAll(elements ...E) bool {
	for _, element := range elements {
		if !s.Contains(element) {
			return false
		}
	}
	return true
}

// ContainsAny reports whether at least one supplied element is present.
func (s Set[E]) ContainsAny(elements ...E) bool {
	if len(s) == 0 {
		return false
	}
	for _, element := range elements {
		if s.Contains(element) {
			return true
		}
	}
	return false
}

// Equal reports whether s and other contain the exact same elements.
func (s Set[E]) Equal(other Set[E]) bool {
	return maps.Equal(s, other)
}

// IsSubset reports whether every element of s is also in other.
func (s Set[E]) IsSubset(other Set[E]) bool {
	if len(s) > len(other) {
		return false
	}
	for e := range s {
		if !other.Contains(e) {
			return false
		}
	}
	return true
}

// IsSuperset reports whether s contains every element of other.
func (s Set[E]) IsSuperset(other Set[E]) bool {
	return other.IsSubset(s)
}

// IsDisjoint reports whether s and other share no elements.
func (s Set[E]) IsDisjoint(other Set[E]) bool {
	small, large := s, other
	if len(small) > len(large) {
		small, large = large, small
	}
	for e := range small {
		if large.Contains(e) {
			return false
		}
	}
	return true
}

// Or returns a new set containing the union.
func (s Set[E]) Or(other Set[E]) Set[E] {
	large, small := s, other
	if len(large) < len(small) {
		large, small = small, large
	}
	res := large.Clone()
	if len(small) > 0 {
		maps.Copy(res, small)
	}
	return res
}

// OrWith adds all elements of other into s in place.
func (s Set[E]) OrWith(other Set[E]) {
	if len(other) == 0 {
		return
	}
	maps.Copy(s, other)
}

// And returns a new set containing the intersection.
func (s Set[E]) And(other Set[E]) Set[E] {
	large, small := s, other
	if len(large) < len(small) {
		large, small = small, large
	}
	if len(small) == 0 {
		return Set_[E](0)
	}
	res := Set_[E](0)
	for e := range small {
		if large.Contains(e) {
			res[e] = Unit{}
		}
	}
	return res
}

// AndWith retains only elements of s that are also present in other.
func (s Set[E]) AndWith(other Set[E]) {
	if len(s) == 0 {
		return
	}
	if len(other) == 0 {
		clear(s)
		return
	}
	for e := range s {
		if !other.Contains(e) {
			delete(s, e)
		}
	}
}

// Sub returns a new set containing elements absent from other.
func (s Set[E]) Sub(other Set[E]) Set[E] {
	if len(s) == 0 {
		return Set_[E](0)
	}
	if len(other) == 0 {
		return s.Clone()
	}
	if len(s)/2 < len(other) {
		res := Set_[E](0)
		for e := range s {
			if !other.Contains(e) {
				res[e] = Unit{}
			}
		}
		return res
	}
	res := s.Clone()
	for e := range other {
		delete(res, e)
	}
	return res
}

// SubWith removes all elements present in other from s in place.
func (s Set[E]) SubWith(other Set[E]) {
	if len(s) == 0 || len(other) == 0 {
		return
	}
	if len(s) < len(other) {
		for e := range s {
			if other.Contains(e) {
				delete(s, e)
			}
		}
		return
	}
	for e := range other {
		delete(s, e)
	}
}

// Xor returns a new set containing the symmetric difference.
func (s Set[E]) Xor(other Set[E]) Set[E] {
	large, small := s, other
	if len(large) < len(small) {
		large, small = small, large
	}
	if len(small) == 0 {
		return large.Clone()
	}
	if len(large)/2 >= len(small) {
		res := large.Clone()
		for e := range small {
			if res.Contains(e) {
				delete(res, e)
			} else {
				res[e] = Unit{}
			}
		}
		return res
	}
	res := Set_[E](0)
	for e := range large {
		if !small.Contains(e) {
			res[e] = Unit{}
		}
	}
	for e := range small {
		if !large.Contains(e) {
			res[e] = Unit{}
		}
	}
	return res
}

// XorWith updates s in place to the symmetric difference of s and other.
func (s Set[E]) XorWith(other Set[E]) {
	if len(other) == 0 {
		return
	}
	for e := range other {
		if s.Contains(e) {
			delete(s, e)
		} else {
			s[e] = Unit{}
		}
	}
}

// Clone returns an independent shallow copy.
func (s Set[E]) Clone() Set[E] {
	if s == nil {
		return Set_[E](0)
	}
	return maps.Clone(s)
}

// ToVec returns elements in a new vector with unspecified order; element copies are shallow.
func (s Set[E]) ToVec() Vec[E] {
	v := Vec_[E](len(s))
	for e := range s {
		v.Append(e)
	}
	return v
}

// Clear removes all elements.
func (s Set[E]) Clear() {
	clear(s)
}

// AppendSelf adds an element and returns the updated container.
func (s Set[E]) AppendSelf(element E) Set[E] {
	if s == nil {
		s = Set_[E](1)
	}
	s[element] = Unit{}
	return s
}

// String returns a textual representation.
func (s Set[E]) String() string {
	if len(s) == 0 {
		return "set[]"
	}
	var buf strings.Builder
	buf.WriteString("set[")
	first := true
	for e := range s {
		if !first {
			buf.WriteByte(' ')
		}
		first = false
		fmt.Fprint(&buf, e)
	}
	buf.WriteByte(']')
	return buf.String()
}

// MarshalJSONTo encodes the set elements as a JSON array.
func (s Set[E]) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := enc.WriteToken(jsontext.BeginArray); err != nil {
		return err
	}
	for e := range s {
		if err := json.MarshalEncode(enc, e); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndArray)
}

// UnmarshalJSONFrom decodes a JSON array or null into the receiver.
func (s *Set[E]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if s == nil {
		return _UnmarshalJSONNilPtrErr
	}
	switch dec.PeekKind() {
	case jsontext.KindNull:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*s = Set_[E](0)
		return nil
	case jsontext.KindBeginArray:
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		next := Set_[E](0)
		for dec.PeekKind() != jsontext.KindEndArray {
			var elem E
			if err := json.UnmarshalDecode(dec, &elem); err != nil {
				return err
			}
			next[elem] = Unit{}
		}
		if _, err := dec.ReadToken(); err != nil {
			return err
		}
		*s = next
		return nil
	default:
		kind := dec.PeekKind()
		if err := dec.SkipValue(); err != nil {
			return err
		}
		return fmt.Errorf("set: expected JSON array or null, got %v", kind)
	}
}
