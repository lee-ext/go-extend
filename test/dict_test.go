package test

import (
	"maps"
	"slices"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestDictConstruct(t *testing.T) {
	if d := Dict_[string, int](8); d.Len() != 0 || !d.Empty() {
		t.Errorf("Dict_ = %v", d)
	}
	d := DictOf(KV_("a", 1), KV_("b", 2))
	if !maps.Equal(d, Dict[string, int]{"a": 1, "b": 2}) {
		t.Errorf("DictOf = %v", d)
	}
	if k, v := KV_("a", 1).D(); k != "a" || v != 1 {
		t.Errorf("KV.D = %v,%v", k, v)
	}
	if s := KV_("a", 1).String(); s != "{a:1}" {
		t.Errorf("KV.String = %q", s)
	}
}

func TestDictStore(t *testing.T) {
	d := Dict_[string, int](0)
	d.Store("a", 1)
	if got := d.Load("a"); !got.IsSome() || got.Get() != 1 {
		t.Fatalf("Load(a) = %v", got)
	}
	if got := d.Load("z"); got.IsSome() || got.Get_() != 0 {
		t.Errorf("Load(z) = %v", got)
	}
	if got := d.LoadOrStore("a", 99); got.Get() != 1 || d.Load("a").Get() != 1 {
		t.Errorf("LoadOrStore existing = %v", got)
	}
	if got := d.LoadOrStore("b", 2); got.IsSome() || d.Load("b").Get() != 2 {
		t.Errorf("LoadOrStore absent = %v", got)
	}
	if got := d.LoadAndDelete("b"); got.Get() != 2 || d.Load("b").IsSome() {
		t.Errorf("LoadAndDelete = %v", got)
	}
	if got := d.LoadAndDelete("zz"); got.IsSome() {
		t.Errorf("LoadAndDelete absent = %v", got)
	}
	d.Delete("a")
	if d.Load("a").IsSome() || !d.Empty() {
		t.Errorf("Delete = %v", d)
	}
	if got := d.AppendSelf(KV_("c", 3)); !maps.Equal(got, d) || d.Load("c").Get() != 3 {
		t.Errorf("AppendSelf = %v", got)
	}
	var nilDict Dict[string, int]
	nilDict = nilDict.AppendSelf(KV_("k", 1))
	if nilDict.Load("k").Get() != 1 {
		t.Errorf("nil Dict.AppendSelf = %v", nilDict)
	}
}

func TestDictViews(t *testing.T) {
	d := DictOf(KV_("a", 1), KV_("b", 2))
	keys := d.Keys()
	slices.Sort(keys)
	if !slices.Equal(keys, VecOf("a", "b")) {
		t.Errorf("Keys = %v", keys)
	}
	vals := d.Values()
	slices.Sort(vals)
	if !slices.Equal(vals, VecOf(1, 2)) {
		t.Errorf("Values = %v", vals)
	}
	if v := d.ToVec(); v.Len() != 2 {
		t.Errorf("ToVec = %v", v)
	}
	var sum int
	d.ForEach(func(kv KV[string, int]) { sum += kv.V })
	if sum != 3 {
		t.Errorf("ForEach sum = %d", sum)
	}
	n := 0
	d.ForEachWhile(func(KV[string, int]) bool { n++; return false })
	if n != 1 {
		t.Errorf("ForEachWhile n = %d", n)
	}
	if got := d.Iter().Collect(Dict_[string, int]); !maps.Equal(got, d) {
		t.Errorf("Iter collect = %v", got)
	}
	if raw := d.D(); raw["a"] != 1 || raw["b"] != 2 {
		t.Errorf("Dict.D = %v", raw)
	}
	d.Clear()
	if !d.Empty() {
		t.Errorf("Clear = %v", d)
	}
}

func TestDictExtendedOps(t *testing.T) {
	d := DictOf(KV_("a", 1), KV_("b", 2))
	if !d.Contains("a") || d.Contains("z") {
		t.Error("Contains mismatch")
	}

	calls := 0
	if prev := d.LoadOrStoreFunc("a", func() int { calls++; return 10 }); !prev.IsSome() || prev.Get() != 1 || calls != 0 {
		t.Fatalf("LoadOrStoreFunc existing = %v, calls=%d", prev, calls)
	}
	if prev := d.LoadOrStoreFunc("c", func() int { calls++; return 3 }); prev.IsSome() || calls != 1 || d.Load("c").Get() != 3 {
		t.Fatalf("LoadOrStoreFunc absent = %v, calls=%d", prev, calls)
	}

	if v := d.GetOrInsert("b", func() int { calls++; return 20 }); v != 2 || calls != 1 {
		t.Fatalf("GetOrInsert existing = %d, calls=%d", v, calls)
	}
	if v := d.GetOrInsert("d", func() int { calls++; return 4 }); v != 4 || calls != 2 || d.Load("d").Get() != 4 {
		t.Fatalf("GetOrInsert absent = %d, calls=%d", v, calls)
	}

	ks := d.KeySet()
	if !ks.Equal(SetOf("a", "b", "c", "d")) {
		t.Errorf("KeySet = %v", ks)
	}

	cloned := d.Clone()
	cloned.Store("e", 5)
	if d.Contains("e") || !cloned.Contains("e") {
		t.Error("Clone must be independent")
	}
	var nilDict Dict[string, int]
	clonedNil := nilDict.Clone()
	clonedNil.Store("x", 1)
	if !clonedNil.Contains("x") || nilDict.Contains("x") {
		t.Error("nil Clone must be mutable and independent")
	}

	d.Merge(DictOf(KV_("b", 20), KV_("f", 6)))
	d.Merge(nil)
	if d.Load("b").Get() != 20 || d.Load("f").Get() != 6 {
		t.Fatalf("Merge = %v", d)
	}
	if !d.EqualFunc(d.Clone(), func(a, b int) bool { return a == b }) {
		t.Error("EqualFunc should be true for clone")
	}

	d.Deletes("a", "missing")
	if d.Contains("a") || d.Len() != 4 {
		t.Fatalf("Deletes = %v", d)
	}
	d.DeleteFunc(func(_ string, v int) bool { return v >= 6 })
	if !d.EqualFunc(DictOf(KV_("c", 3), KV_("d", 4)), func(a, b int) bool { return a == b }) {
		t.Fatalf("DeleteFunc = %v", d)
	}
}

func TestMDictStore(t *testing.T) {
	m := MDict_[string, int](0)
	m.Store("a", 1)
	m.Store("a", 2)
	if got := m.Load("a").Get(); !slices.Equal(got, VecOf(1, 2)) {
		t.Fatalf("Load(a) = %v", got)
	}
	m.MStore("b", 3, 4)
	if got := m.Load("b").Get(); !slices.Equal(got, VecOf(3, 4)) {
		t.Fatalf("Load(b) = %v", got)
	}
	if m.Load("z").IsSome() {
		t.Error("absent Load should be None")
	}
	if old := m.LoadOrMStore("c", 5, 6); old.IsSome() {
		t.Errorf("LoadOrMStore absent old = %v", old)
	}
	if got := m.Load("c").Get(); !slices.Equal(got, VecOf(5, 6)) {
		t.Errorf("LoadOrMStore stored = %v", got)
	}
	if old := m.LoadOrMStore("c", 9); !old.IsSome() || !slices.Equal(old.Get(), VecOf(5, 6)) {
		t.Errorf("LoadOrMStore existing old = %v", old)
	}
	if got := m.Load("c").Get(); !slices.Equal(got, VecOf(5, 6)) {
		t.Errorf("LoadOrMStore should not overwrite, got %v", got)
	}
	if got := m.LoadAndDelete("a"); !got.IsSome() || !slices.Equal(got.Get(), VecOf(1, 2)) || m.Load("a").IsSome() {
		t.Errorf("LoadAndDelete = %v", got)
	}
	if got := m.LoadAndDelete("missing"); got.IsSome() {
		t.Errorf("LoadAndDelete absent = %v", got)
	}
	// Distinguish absent key from present key mapped to nil slice.
	m.MStore("nilKey")
	if old := m.LoadOrMStore("nilKey", 1); !old.IsSome() || old.Get() != nil {
		t.Errorf("LoadOrMStore on nil entry = %v", old)
	}
	if got := m.LoadAndDelete("nilKey"); !got.IsSome() || got.Get() != nil {
		t.Errorf("LoadAndDelete on nil entry = %v", got)
	}
	if raw := m.D(); raw["c"] == nil {
		t.Errorf("MDict.D() = %v", raw)
	}
	m.Delete("b")
	if m.Load("b").IsSome() {
		t.Error("Delete failed")
	}
	if got := m.AppendSelf(KV_("d", 7)); !slices.Equal(got.Load("d").Get(), VecOf(7)) {
		t.Errorf("AppendSelf = %v", got)
	}
	var nilMDict MDict[string, int]
	nilMDict = nilMDict.AppendSelf(KV_("k", 9))
	if !slices.Equal(nilMDict.Load("k").Get(), VecOf(9)) {
		t.Errorf("nil MDict.AppendSelf = %v", nilMDict)
	}
}

func TestMDictViews(t *testing.T) {
	m := MDictOf(KV_("a", VecOf(1, 2)), KV_("b", VecOf(3)))
	if m.Len() != 2 || m.Empty() {
		t.Fatalf("MDictOf len = %d", m.Len())
	}
	keys := m.Keys()
	slices.Sort(keys)
	if !slices.Equal(keys, VecOf("a", "b")) {
		t.Errorf("Keys = %v", keys)
	}
	if v := m.Values(); v.Len() != 2 {
		t.Errorf("Values = %v", v)
	}
	if v := m.ToVec(); v.Len() != 2 {
		t.Errorf("ToVec = %v", v)
	}
	total := 0
	m.ForEach(func(kv KV[string, Vec[int]]) { total += kv.V.Len() })
	if total != 3 {
		t.Errorf("ForEach total = %d", total)
	}
	n := 0
	m.ForEachWhile(func(KV[string, Vec[int]]) bool { n++; return false })
	if n != 1 {
		t.Errorf("ForEachWhile n = %d", n)
	}
	if got := m.Iter().Collect(Vec_[KV[string, Vec[int]]]); got.Len() != 2 {
		t.Errorf("Iter collect = %v", got)
	}
	m.Clear()
	if !m.Empty() || m.Len() != 0 {
		t.Errorf("Clear = %v", m)
	}
}

func TestMDictExtendedOps(t *testing.T) {
	m := MDictOf(KV_("a", VecOf(1, 2)), KV_("b", VecOf(3)))
	if !m.Contains("a") || m.Contains("z") || m.Count() != 3 {
		t.Fatalf("Contains/Count = %v, %d", m.Contains("a"), m.Count())
	}
	if !m.KeySet().Equal(SetOf("a", "b")) {
		t.Errorf("KeySet = %v", m.KeySet())
	}

	cloned := m.Clone()
	cloned.Store("a", 99)
	cloned.Store("c", 10)
	if !slices.Equal(m.Load("a").Get(), VecOf(1, 2)) || m.Contains("c") {
		t.Errorf("Clone must copy map and value slices independently: m=%v cloned=%v", m, cloned)
	}
	var nilMDict MDict[string, int]
	clonedNil := nilMDict.Clone()
	clonedNil.Store("x", 1)
	if !clonedNil.Contains("x") || nilMDict.Contains("x") {
		t.Error("nil MDict.Clone must be mutable and independent")
	}

	m.Merge(MDictOf(KV_("a", VecOf(4)), KV_("c", VecOf(5, 6))))
	m.Merge(nil)
	if !slices.Equal(m.Load("a").Get(), VecOf(1, 2, 4)) || !slices.Equal(m.Load("c").Get(), VecOf(5, 6)) || m.Count() != 6 {
		t.Fatalf("Merge = %v, count=%d", m, m.Count())
	}

	m.Deletes("b", "missing")
	if m.Contains("b") || m.Len() != 2 {
		t.Fatalf("Deletes = %v", m)
	}
	m.DeleteFunc(func(_ string, vs Vec[int]) bool { return len(vs) < 3 })
	if !m.KeySet().Equal(SetOf("a")) {
		t.Fatalf("DeleteFunc = %v", m)
	}
}

func TestGroupByRoundTrip(t *testing.T) {
	type item struct {
		Kind string
		No   int
	}
	src := VecOf(item{"a", 1}, item{"b", 2}, item{"a", 3})
	g := GroupBy(src, func(i item) string { return i.Kind })
	if got := g.Load("a").Get(); !slices.Equal(got, VecOf(item{"a", 1}, item{"a", 3})) {
		t.Errorf("GroupBy = %v", g)
	}
	vg := VGroupBy(src, func(i item) (string, int) { return i.Kind, i.No })
	if !slices.Equal(vg.Load("a").Get(), VecOf(1, 3)) {
		t.Errorf("VGroupBy = %v", vg)
	}
}
