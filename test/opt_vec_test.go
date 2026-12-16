package test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestOptVecBasics(t *testing.T) {
	v := OptVec_[int](10)
	if !v.Empty() || v.Len() != 0 || v.Cap() != 10 || v.Count() != 0 {
		t.Fatalf("new OptVec len=%d cap=%d count=%d", v.Len(), v.Cap(), v.Count())
	}
	if v.First().IsSome() || v.Last().IsSome() || v.Pop().IsSome() {
		t.Error("empty OptVec endpoints/Pop must be None")
	}

	v.Append(Some(10))
	v.Append(None[int]())
	v.Appends(Some(30), None[int](), Some(50))
	if v.Len() != 5 || v.Count() != 3 || v.Empty() {
		t.Fatalf("after appends len=%d count=%d", v.Len(), v.Count())
	}
	if !v.IsSome(0) || v.IsSome(1) || !v.IsSome(4) || v.IsSome(-1) || v.IsSome(5) {
		t.Error("IsSome mismatch")
	}
	if v.Get(0).Get() != 10 || v.Get(1).IsSome() || v.Get(2).Get() != 30 || v.Get(-1).IsSome() || v.Get(5).IsSome() {
		t.Error("Get mismatch")
	}
	if v.First().Get() != 10 || v.Last().Get() != 50 {
		t.Errorf("First/Last = %v/%v", v.First(), v.Last())
	}

	v.SetSome(1, 20)
	v.SetNone(2)
	v.Set(3, Some(40))
	v.Set(0, None[int]())
	if v.Count() != 3 || v.Get(0).IsSome() || v.Get(1).Get() != 20 || v.Get(2).IsSome() || v.Get(3).Get() != 40 {
		t.Fatalf("after Set = %v count=%d", v.ToVec(), v.Count())
	}
	for _, bad := range []int{-1, 5} {
		if !panics(func() { v.Set(bad, Some(1)) }) ||
			!panics(func() { v.SetSome(bad, 1) }) ||
			!panics(func() { v.SetNone(bad) }) {
			t.Errorf("Set*(%d) should panic", bad)
		}
	}

	if got := v.Pop(); !got.IsSome() || got.Get() != 50 || v.Len() != 4 || v.Count() != 2 {
		t.Fatalf("Pop = %v len=%d count=%d", got, v.Len(), v.Count())
	}
	// Appending None after Pop must not resurrect the popped bit.
	v.Append(None[int]())
	if v.IsSome(4) || v.Get(4).IsSome() || v.Count() != 2 {
		t.Fatalf("Append(None) after Pop saw stale bit: %v", v.ToVec())
	}
	if got := v.Pop(); got.IsSome() || v.Len() != 4 {
		t.Fatalf("Pop(None) = %v len=%d", got, v.Len())
	}

	clone := v.Clone()
	clone.SetSome(0, 99)
	if v.IsSome(0) || clone.Get(0).Get() != 99 {
		t.Error("Clone must be independent")
	}

	v.Clear()
	if !v.Empty() || v.Len() != 0 || v.Count() != 0 || v.Cap() == 0 {
		t.Fatalf("Clear len=%d count=%d cap=%d", v.Len(), v.Count(), v.Cap())
	}
	v.Append(None[int]())
	if v.IsSome(0) || v.Count() != 0 {
		t.Error("Append(None) after Clear must stay absent")
	}

	// Value copy / AppendSelf must not make Count() exceed Len().
	base := OptVec_[int](8)
	base.Append(Some(1))
	extended := base.AppendSelf(Some(2))
	if base.Len() != 1 || base.Count() != 1 || extended.Len() != 2 || extended.Count() != 2 {
		t.Fatalf("Count/Len after AppendSelf: base=(%d,%d) ext=(%d,%d)", base.Len(), base.Count(), extended.Len(), extended.Count())
	}
}

func TestOptVecInitIterAndJSON(t *testing.T) {
	v := OptVecInit(4, func(i int) Opt[int] {
		return Opt_(i*10, i%2 == 0)
	})
	want := VecOf(Some(0), None[int](), Some(20), None[int]())
	if !slices.Equal(v.ToVec(), want) || v.Count() != 2 {
		t.Fatalf("OptVecInit = %v count=%d", v.ToVec(), v.Count())
	}
	zeroInit := OptVecInit[int](3, nil)
	if zeroInit.Len() != 3 || zeroInit.Count() != 0 {
		t.Fatalf("OptVecInit(nil) len=%d count=%d", zeroInit.Len(), zeroInit.Count())
	}

	var seen []Opt[int]
	v.ForEach(func(o Opt[int]) { seen = append(seen, o) })
	if !slices.Equal(seen, want) {
		t.Errorf("ForEach = %v", seen)
	}
	stopped := 0
	if v.ForEachWhile(func(Opt[int]) bool { stopped++; return stopped < 2 }) {
		t.Error("ForEachWhile early stop returned true")
	}
	if stopped != 2 {
		t.Errorf("ForEachWhile stopped = %d", stopped)
	}
	if !v.ForEachWhile(func(Opt[int]) bool { return true }) {
		t.Error("ForEachWhile full returned false")
	}

	collected := v.Iter().Collect(OptVec_[int])
	if !slices.Equal(collected.ToVec(), want) {
		t.Errorf("Iter.Collect = %v", collected.ToVec())
	}

	of := OptVecOf(Some(1), None[int](), Some(3))
	data, err := json.Marshal(of)
	if err != nil || string(data) != "[1,null,3]" {
		t.Fatalf("Marshal(OptVec) = %s, %v", data, err)
	}
	dataStr, err := json.Marshal(of, json.StringifyNumbers(true))
	if err != nil || string(dataStr) != `["1",null,"3"]` {
		t.Fatalf("Marshal(OptVec, StringifyNumbers) = %s, %v", dataStr, err)
	}
	var decoded OptVec[int]
	if err := json.Unmarshal(dataStr, &decoded, json.StringifyNumbers(true)); err != nil || !slices.Equal(decoded.ToVec(), of.ToVec()) {
		t.Fatalf("Unmarshal(OptVec, StringifyNumbers) = %v, %v", decoded.ToVec(), err)
	}
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil || !decoded.Empty() {
		t.Fatalf("Unmarshal(OptVec, null) = %v, %v", decoded.ToVec(), err)
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), &decoded); err == nil {
		t.Error("Unmarshal(OptVec, object) should fail")
	}
	if err := (*OptVec[int])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`[]`))); err == nil {
		t.Error("nil OptVec UnmarshalJSONFrom should error")
	}
}

func TestOptVecFrom(t *testing.T) {
	// Empty / nil inputs
	if v := OptVecFrom[int](nil, nil); !v.Empty() || v.Len() != 0 || v.Count() != 0 {
		t.Fatalf("OptVecFrom(nil, nil) len=%d count=%d", v.Len(), v.Count())
	}
	if v := OptVecFrom([]int{}, []bool{}); !v.Empty() || v.Len() != 0 || v.Count() != 0 {
		t.Fatalf("OptVecFrom(empty) len=%d count=%d", v.Len(), v.Count())
	}

	// Mismatched lengths must panic
	if !panics(func() { OptVecFrom([]int{1, 2}, []bool{true}) }) {
		t.Error("OptVecFrom should panic when values is longer than present")
	}
	if !panics(func() { OptVecFrom([]int{1}, []bool{true, false}) }) {
		t.Error("OptVecFrom should panic when present is longer than values")
	}

	// Independent storage across multiple slots
	values := []int{0, 10, 20, 30, 40, 50, 60, 70, 80, 90}
	present := []bool{true, false, true, false, false, false, false, false, false, true}
	v := OptVecFrom(values, present)
	values[0] = 999
	present[0] = false
	present[1] = true
	if v.Len() != 10 || v.Count() != 3 {
		t.Fatalf("OptVecFrom len=%d count=%d, want 10, 3", v.Len(), v.Count())
	}
	if v.Get(0).Get() != 0 || v.Get(1).IsSome() || v.Get(2).Get() != 20 || v.Get(8).IsSome() || v.Get(9).Get() != 90 {
		t.Fatalf("OptVecFrom values = %v", v.ToVec())
	}

	// All absent slots stay valid and mutable
	allNone := OptVecFrom([]string{"a", "b"}, []bool{false, false})
	if allNone.Len() != 2 || allNone.Count() != 0 || allNone.Get(0).IsSome() || allNone.Get(1).IsSome() {
		t.Fatalf("OptVecFrom all false = %v", allNone.ToVec())
	}
	allNone.SetSome(1, "ok")
	if allNone.Count() != 1 || allNone.Get(1).Get() != "ok" {
		t.Fatalf("OptVecFrom mutate after all false = %v", allNone.ToVec())
	}
}

func TestOptVecExtendedOps(t *testing.T) {
	var empty OptVec[int]
	if empty.String() != "optvec[]" || !empty.Values().Empty() {
		t.Fatalf("empty String=%q Values=%v", empty.String(), empty.Values())
	}

	v := OptVec_[int](1)
	v.Grow(8)
	if v.Cap() < 8 {
		t.Fatalf("Grow cap = %d", v.Cap())
	}
	v.AppendSome(10)
	v.AppendNone()
	v.AppendSome(30)
	v.AppendSome(40)
	v.Clip()
	if v.Cap() != 4 || v.String() != "optvec[some(10) none some(30) some(40)]" {
		t.Fatalf("Cap=%d String=%q", v.Cap(), v.String())
	}
	if !slices.Equal(v.Values(), VecOf(10, 30, 40)) {
		t.Errorf("Values = %v", v.Values())
	}

	if got := slices.Collect(v.ToSeq()); !slices.Equal(got, []Opt[int]{Some(10), None[int](), Some(30), Some(40)}) {
		t.Errorf("ToSeq = %v", got)
	}
	var seq2Idxs []int
	for i, elem := range v.ToSeq2() {
		seq2Idxs = append(seq2Idxs, i)
		if i == 1 && elem.IsSome() {
			t.Error("ToSeq2 index 1 should be None")
		}
		if i == 2 {
			break
		}
	}
	if !slices.Equal(seq2Idxs, []int{0, 1, 2}) {
		t.Errorf("ToSeq2 early stop = %v", seq2Idxs)
	}

	v.Reverse()
	if !slices.Equal(v.ToVec(), VecOf(Some(40), Some(30), None[int](), Some(10))) {
		t.Fatalf("Reverse = %v", v.ToVec())
	}

	if got := v.SwapRemove(1); !got.IsSome() || got.Get() != 30 || !slices.Equal(v.ToVec(), VecOf(Some(40), Some(10), None[int]())) {
		t.Fatalf("SwapRemove(1) = %v, vec=%v", got, v.ToVec())
	}
	if got := v.SwapRemove(2); got.IsSome() || v.Len() != 2 {
		t.Fatalf("SwapRemove(none) = %v, len=%d", got, v.Len())
	}
	if v.SwapRemove(-1).IsSome() || v.SwapRemove(v.Len()).IsSome() {
		t.Error("out of range SwapRemove should be None")
	}

	v.AppendSome(50)
	v.AppendNone()
	v.RemoveAt(0)
	if !slices.Equal(v.ToVec(), VecOf(Some(10), Some(50), None[int]())) {
		t.Fatalf("RemoveAt = %v", v.ToVec())
	}
	v.RemoveRange(1, 3)
	if !slices.Equal(v.ToVec(), VecOf(Some(10))) {
		t.Fatalf("RemoveRange = %v", v.ToVec())
	}
}
