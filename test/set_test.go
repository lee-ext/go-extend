package test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"slices"
	"strings"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestSetConstruct(t *testing.T) {
	if s := Set_[int](8); s.Len() != 0 || !s.Empty() {
		t.Errorf("Set_ len=%d", s.Len())
	}
	s := SetOf(1, 2, 2, 3)
	if s.Len() != 3 {
		t.Errorf("SetOf should dedup, len=%d", s.Len())
	}
	if !maps.Equal(s, Set[int]{1: {}, 2: {}, 3: {}}) {
		t.Errorf("SetOf = %v", s)
	}
}

func TestSetBasicOps(t *testing.T) {
	s := Set_[int](0)
	s.Insert(1)
	s.Insert(1)
	s.Insert(2)
	if s.Len() != 2 || !s.Contains(1) || s.Contains(3) {
		t.Fatalf("Insert = %v", s)
	}
	s.Remove(1)
	if s.Contains(1) || s.Len() != 1 {
		t.Fatalf("Remove = %v", s)
	}
	if got := s.AppendSelf(7); !got.Contains(7) || got.Len() != 2 {
		t.Errorf("AppendSelf = %v", got)
	}
	var nilSet Set[int]
	nilSet = nilSet.AppendSelf(42)
	if !nilSet.Contains(42) || nilSet.Len() != 1 {
		t.Errorf("nil Set.AppendSelf = %v", nilSet)
	}
	var seen []int
	s.ForEach(func(e int) { seen = append(seen, e) })
	slices.Sort(seen)
	if !slices.Equal(seen, []int{2, 7}) {
		t.Errorf("ForEach = %v", seen)
	}
	n := 0
	s.ForEachWhile(func(int) bool { n++; return false })
	if n != 1 {
		t.Errorf("ForEachWhile n = %d", n)
	}
	if v := s.ToVec(); v.Len() != 2 {
		t.Errorf("ToVec = %v", v)
	}
	if it := s.Iter().Collect(Set_[int]); it.Len() != 2 {
		t.Errorf("Iter collect = %v", it)
	}
	s.Clear()
	if !s.Empty() || s.Len() != 0 {
		t.Errorf("Clear = %v", s)
	}
	if Set_[int](0).String() != "set[]" || (Set[int])(nil).String() != "set[]" {
		t.Errorf("empty String = %q / %q", Set_[int](0).String(), (Set[int])(nil).String())
	}
	if SetOf(1).String() != "set[1]" {
		t.Errorf("String = %s", SetOf(1).String())
	}
	if got := SetOf(1, 2).String(); got != "set[1 2]" && got != "set[2 1]" {
		t.Errorf("multi String = %q", got)
	}
}

func TestSetBatchAndPredicates(t *testing.T) {
	s := Set_[int](0)
	s.Inserts(1, 2, 3, 2)
	if !s.Equal(SetOf(1, 2, 3)) {
		t.Fatalf("Inserts = %v", s)
	}
	if !s.ContainsAll() || !s.ContainsAll(1, 3) || s.ContainsAll(1, 4) {
		t.Error("ContainsAll mismatch")
	}
	if s.ContainsAny() || !s.ContainsAny(4, 2) || s.ContainsAny(4, 5) {
		t.Error("ContainsAny mismatch")
	}
	var nilSet Set[int]
	if !nilSet.ContainsAll() || nilSet.ContainsAll(1) || nilSet.ContainsAny(1) {
		t.Error("nil Set ContainsAll/ContainsAny mismatch")
	}

	s.Removes(2, 99)
	if !s.Equal(SetOf(1, 3)) {
		t.Fatalf("Removes = %v", s)
	}
	nilSet.Removes(1, 2) // no-op on nil

	a := SetOf(1, 2)
	b := SetOf(1, 2, 3)
	c := SetOf(3, 4)
	if !a.IsSubset(b) || b.IsSubset(a) || !a.IsSubset(a) || !nilSet.IsSubset(a) {
		t.Error("IsSubset mismatch")
	}
	if a.IsSubset(SetOf(1, 4)) {
		t.Error("non-subset reported as subset")
	}
	if !b.IsSuperset(a) || a.IsSuperset(b) || !a.IsSuperset(nilSet) {
		t.Error("IsSuperset mismatch")
	}
	if !a.IsDisjoint(c) || !c.IsDisjoint(a) || a.IsDisjoint(b) || b.IsDisjoint(a) || !nilSet.IsDisjoint(b) {
		t.Error("IsDisjoint mismatch")
	}

	cloned := a.Clone()
	cloned.Insert(9)
	if a.Contains(9) || !cloned.Equal(SetOf(1, 2, 9)) {
		t.Error("Clone must be independent")
	}
	clonedNil := nilSet.Clone()
	if clonedNil == nil || !clonedNil.Empty() {
		t.Fatalf("nil Clone = %#v", clonedNil)
	}
	clonedNil.Insert(5)
	if !clonedNil.Contains(5) {
		t.Error("nil Clone must be mutable")
	}
}

func TestSetAlgebra(t *testing.T) {
	a, b := SetOf(1, 2, 3), SetOf(3, 4)
	if got := a.Or(b); !maps.Equal(got, Set[int]{1: {}, 2: {}, 3: {}, 4: {}}) {
		t.Errorf("Or = %v", got)
	}
	if got := b.Or(a); !maps.Equal(got, Set[int]{1: {}, 2: {}, 3: {}, 4: {}}) {
		t.Errorf("Or reversed = %v", got)
	}
	if got := a.And(b); !maps.Equal(got, Set[int]{3: {}}) {
		t.Errorf("And = %v", got)
	}
	if got := b.And(a); !maps.Equal(got, Set[int]{3: {}}) {
		t.Errorf("And reversed = %v", got)
	}
	if got := a.Sub(b); !maps.Equal(got, Set[int]{1: {}, 2: {}}) {
		t.Errorf("Sub = %v", got)
	}
	if got := b.Sub(a); !maps.Equal(got, Set[int]{4: {}}) {
		t.Errorf("Sub reversed = %v", got)
	}
	if got := a.Xor(b); !maps.Equal(got, Set[int]{1: {}, 2: {}, 4: {}}) {
		t.Errorf("Xor = %v", got)
	}
	if a.Contains(4) || !a.Contains(1) || b.Len() != 2 {
		t.Error("set algebra must not mutate operands")
	}
}

func TestSetAlgebraEdge(t *testing.T) {
	e, a := Set[int]{}, SetOf(1, 2)
	if got := a.Or(e); !maps.Equal(got, a) {
		t.Errorf("Or empty = %v", got)
	}
	if got := a.And(e); got.Len() != 0 {
		t.Errorf("And empty = %v", got)
	}
	if got := a.Sub(e); !maps.Equal(got, a) {
		t.Errorf("Sub empty = %v", got)
	}
	if got := e.Sub(a); got.Len() != 0 {
		t.Errorf("empty Sub = %v", got)
	}
	if got := a.Xor(e); !maps.Equal(got, a) {
		t.Errorf("Xor empty = %v", got)
	}
	if got := a.Xor(maps.Clone(a)); got.Len() != 0 {
		t.Errorf("Xor self = %v", got)
	}
	if got := a.Xor(a); got.Len() != 0 {
		t.Errorf("Xor aliased self = %v", got)
	}
	// force the large-branch of Sub and Xor
	big := Set_[int](0)
	for i := range 100 {
		big.Insert(i)
	}
	if got := big.Sub(SetOf(0, 1, 2)); got.Len() != 97 || got.Contains(0) {
		t.Errorf("big Sub len = %d", got.Len())
	}
	if got := big.Xor(SetOf(0, 1, 200)); got.Len() != 99 || got.Contains(0) || got.Contains(1) || !got.Contains(200) {
		t.Errorf("big Xor len = %d", got.Len())
	}
	if got := SetOf(0, 1, 200).Xor(big); got.Len() != 99 || got.Contains(0) || !got.Contains(200) {
		t.Errorf("big Xor reversed len = %d", got.Len())
	}
}

func TestSetInPlaceAlgebra(t *testing.T) {
	a := SetOf(1, 2, 3)
	a.OrWith(SetOf(3, 4))
	if !a.Equal(SetOf(1, 2, 3, 4)) {
		t.Fatalf("OrWith = %v", a)
	}
	a.OrWith(nil)
	if a.Len() != 4 {
		t.Fatalf("OrWith(nil) = %v", a)
	}

	a.AndWith(SetOf(2, 3, 5))
	if !a.Equal(SetOf(2, 3)) {
		t.Fatalf("AndWith = %v", a)
	}
	a.AndWith(Set_[int](0))
	if !a.Empty() {
		t.Fatalf("AndWith(empty) = %v", a)
	}

	// SubWith both size branches
	sSmall := SetOf(1, 2, 3)
	sSmall.SubWith(SetOf(2, 3, 4, 5, 6))
	if !sSmall.Equal(SetOf(1)) {
		t.Fatalf("SubWith(smaller) = %v", sSmall)
	}
	sLarge := SetOf(1, 2, 3, 4, 5)
	sLarge.SubWith(SetOf(2, 4))
	if !sLarge.Equal(SetOf(1, 3, 5)) {
		t.Fatalf("SubWith(larger) = %v", sLarge)
	}

	x := SetOf(1, 2, 3)
	x.XorWith(SetOf(3, 4))
	if !x.Equal(SetOf(1, 2, 4)) {
		t.Fatalf("XorWith = %v", x)
	}
	x.XorWith(nil)
	if !x.Equal(SetOf(1, 2, 4)) {
		t.Fatalf("XorWith(nil) = %v", x)
	}

	// Aliased self operations
	s1 := SetOf(1, 2, 3)
	s1.OrWith(s1)
	if !s1.Equal(SetOf(1, 2, 3)) {
		t.Errorf("self OrWith = %v", s1)
	}
	s1.AndWith(s1)
	if !s1.Equal(SetOf(1, 2, 3)) {
		t.Errorf("self AndWith = %v", s1)
	}
	s1.SubWith(s1)
	if !s1.Empty() {
		t.Errorf("self SubWith = %v", s1)
	}
	s2 := SetOf(1, 2, 3)
	s2.XorWith(s2)
	if !s2.Empty() {
		t.Errorf("self XorWith = %v", s2)
	}

	// Nil receiver no-op cases
	var nilSet Set[int]
	nilSet.OrWith(nil)
	nilSet.AndWith(SetOf(1))
	nilSet.SubWith(SetOf(1))
	nilSet.XorWith(nil)
	if !nilSet.Empty() {
		t.Errorf("nil in-place ops should remain empty")
	}
}

func TestSetAlgebraZeroValueProducesMutableSet(t *testing.T) {
	var zero Set[int]
	empty := Set_[int](0)
	for _, tc := range []struct {
		name string
		set  Set[int]
	}{
		{"union", zero.Or(empty)},
		{"intersection", zero.And(zero)},
		{"difference", zero.Sub(zero)},
		{"symmetric difference", zero.Xor(empty)},
	} {
		if tc.set == nil || !tc.set.Empty() {
			t.Errorf("%s should return a new empty set, got %#v", tc.name, tc.set)
			continue
		}
		tc.set.Insert(1)
		if !tc.set.Contains(1) || !empty.Empty() {
			t.Errorf("%s must return independent mutable storage", tc.name)
		}
	}
}

func TestSetJSON(t *testing.T) {
	b, err := json.Marshal(SetOf(5))
	if err != nil || string(b) != "[5]" {
		t.Errorf("Marshal = %s, %v", b, err)
	}
	var s Set[int]
	if err := json.Unmarshal([]byte(`[1,2,2,3]`), &s); err != nil {
		t.Fatalf("Unmarshal err = %v", err)
	}
	if s.Len() != 3 || !s.Contains(2) {
		t.Errorf("Unmarshal = %v", s)
	}
	if err := json.Unmarshal([]byte(`bad`), &s); err == nil {
		t.Error("Unmarshal should fail on bad input")
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), &s); err == nil || s.Len() != 3 {
		t.Errorf("Unmarshal object should fail and preserve set, got %v, %v", s, err)
	}

	// JSON v2 options propagation
	b, err = json.Marshal(SetOf(5), json.StringifyNumbers(true))
	if err != nil || string(b) != `["5"]` {
		t.Errorf("Marshal(Set, StringifyNumbers) = %s, %v", b, err)
	}
	var sStr Set[int]
	if err := json.Unmarshal([]byte(`["1","2","2"]`), &sStr, json.StringifyNumbers(true)); err != nil || sStr.Len() != 2 || !sStr.Contains(1) || !sStr.Contains(2) {
		t.Errorf("Unmarshal(Set, StringifyNumbers) = %v, %v", sStr, err)
	}

	// Set[byte] encodes/decodes as JSON array, not base64
	sb := SetOf[byte](7)
	bb, err := json.Marshal(sb)
	if err != nil || string(bb) != "[7]" {
		t.Errorf("Marshal(Set[byte]) = %s, %v", bb, err)
	}
	var sb2 Set[byte]
	if err := json.Unmarshal([]byte(`[1,2,3,2]`), &sb2); err != nil || sb2.Len() != 3 || !sb2.Contains(1) || !sb2.Contains(3) {
		t.Errorf("Unmarshal(Set[byte]) = %v, %v", sb2, err)
	}
	if err := json.Unmarshal([]byte(`null`), &sb2); err != nil || !sb2.Empty() {
		t.Errorf("Unmarshal(Set, null) = %v, %v", sb2, err)
	}
	if err := (*Set[int])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`[]`))); err == nil {
		t.Error("nil Set UnmarshalJSONFrom should error")
	}
}
