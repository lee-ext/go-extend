package test

import (
	"maps"
	"slices"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestIterMapFilter(t *testing.T) {
	src := VecOf(1, 2, 3, 4, 5)
	doubled := IterMap(src.Iter(), func(i int) int { return i * 2 })
	got := IntactTo(doubled, Vec_[int])
	if !slices.Equal(got, VecOf(2, 4, 6, 8, 10)) {
		t.Errorf("IterMap = %v", got)
	}
	got = IntactTo(src.Iter().Filter(func(i int) bool { return i%2 == 0 }), Vec_[int])
	if !slices.Equal(got, VecOf(2, 4)) {
		t.Errorf("Filter = %v", got)
	}
	filtered := src.Iter().Filter(func(i int) bool { return i > 1 })
	got = IntactTo(IterMap(filtered, func(i int) int { return i * 10 }), Vec_[int])
	if !slices.Equal(got, VecOf(20, 30, 40, 50)) {
		t.Errorf("chained = %v", got)
	}
}

func TestIterFilterMap(t *testing.T) {
	src := VecOf(1, 2, 3, 4)
	evens := IterFilterMap(src.Iter(), func(i int) Opt[int] {
		if i%2 == 0 {
			return Some(i)
		}
		return None[int]()
	})
	got := IntactTo(evens, Vec_[int])
	if !slices.Equal(got, VecOf(2, 4)) {
		t.Errorf("IterFilterMap = %v", got)
	}
}

func TestIterFlatMap(t *testing.T) {
	src := VecOf(1, 2, 3)
	expand := func(i int) Vec[int] { return VecOf(i, i*10) }
	got := IntactTo(IterFlatMap(src.Iter(), expand), Vec_[int])
	if !slices.Equal(got, VecOf(1, 10, 2, 20, 3, 30)) {
		t.Errorf("IterFlatMap = %v", got)
	}
	eager := IterFlatMapEager(src.Iter(), expand)
	got = IntactTo(eager, Vec_[int])
	if !slices.Equal(got, VecOf(1, 10, 2, 20, 3, 30)) {
		t.Errorf("IterFlatMapEager = %v", got)
	}
	if eager.Len() != 6 || eager.Empty() {
		t.Errorf("IterFlatMapEager meta len=%d", eager.Len())
	}
}

func TestIterFlatten(t *testing.T) {
	group := VecOf(VecOf(1, 2), VecOf(3), VecOf(4, 5, 6))
	got := IntactTo(IterFlatten(group.Iter()), Vec_[int])
	if !slices.Equal(got, VecOf(1, 2, 3, 4, 5, 6)) {
		t.Errorf("IterFlatten = %v", got)
	}
	nested := VecOf[Iterator[string]](VecOf("a"), DequeOf("b", "c"))
	flat := IterFlatten(nested.Iter())
	if got := IntactTo(flat, Vec_[string]); !slices.Equal(got, VecOf("a", "b", "c")) {
		t.Errorf("IterFlatten with mixed iterator types = %v", got)
	}
}

func TestIterReduce(t *testing.T) {
	src := VecOf(1, 2, 3, 4)
	if sum := Reduce(src.Iter(), 0, func(acc, i int) int { return acc + i }); sum != 10 {
		t.Errorf("Reduce sum = %d", sum)
	}
	if prod := Reduce(src.Iter(), 1, func(acc, i int) int { return acc * i }); prod != 24 {
		t.Errorf("Reduce product = %d", prod)
	}
	empty := Vec[int]{}
	if s := Reduce(empty.Iter(), 7, func(acc, i int) int { return acc + i }); s != 7 {
		t.Errorf("Reduce on empty = %d", s)
	}
}

func TestIterLazy(t *testing.T) {
	// IterMap runs its callback only during traversal.
	calls := 0
	src := VecOf(1, 2, 3)
	lazy := IterMap(src.Iter(), func(i int) int { calls++; return i })
	if calls != 0 {
		t.Errorf("IterMap should be lazy, calls=%d", calls)
	}
	IntactTo(lazy, Vec_[int])
	if calls != 3 {
		t.Errorf("after IntactTo calls=%d", calls)
	}
}

func TestIterMeta(t *testing.T) {
	src := VecOf(1, 2, 3)
	if it := src.Iter(); it.Len() != 3 || it.Empty() {
		t.Errorf("Iter meta len=%d", it.Len())
	}
	empty := Vec[int]{}
	if it := empty.Iter(); it.Len() != 0 || !it.Empty() {
		t.Errorf("empty Iter meta len=%d", it.Len())
	}
	// Filtering can leave the length hint unchanged.
	if it := src.Iter().Filter(func(int) bool { return true }); it.Empty() {
		t.Error("filtered non-empty iter should not be Empty")
	}
}

func TestIterForEachWhile(t *testing.T) {
	src := VecOf(1, 2, 3, 4, 5)
	count := 0
	IterMap(src.Iter(), func(i int) int { return i }).ForEachWhile(func(int) bool {
		count++
		return count < 3
	})
	if count != 3 {
		t.Errorf("ForEachWhile count = %d", count)
	}
	count = 0
	src.Iter().Filter(func(i int) bool { return i%2 == 1 }).ForEachWhile(func(int) bool {
		count++
		return true
	})
	if count != 3 {
		t.Errorf("Filter ForEachWhile count = %d", count)
	}
	count = 0
	IterFilterMap(src.Iter(), func(i int) Opt[int] { return Some(i) }).ForEachWhile(func(int) bool {
		count++
		return count < 2
	})
	if count != 2 {
		t.Errorf("IterFilterMap ForEachWhile count = %d", count)
	}
}

func TestIterCollectTargets(t *testing.T) {
	src := VecOf(1, 2, 2, 3)
	if s := IntactTo(src.Iter(), Set_[int]); s.Len() != 3 {
		t.Errorf("IntactTo Set = %v", s)
	}
	pairs := IterMap(src.Iter(), KeyOf(func(i int) int { return i }))
	if d := IntactTo(pairs, Dict_[int, int]); d.Len() != 3 {
		t.Errorf("IntactTo Dict = %v", d)
	}
	if dq := IntactTo(src.Iter(), Deque_[int]); dq.Len() != 4 {
		t.Errorf("IntactTo Deque = %v", dq)
	}
}

func TestKeyOf(t *testing.T) {
	fn := KeyOf(func(s string) int { return len(s) })
	if kv := fn("abc"); kv.K != 3 || kv.V != "abc" {
		t.Errorf("KeyOf = %v", kv)
	}
	pairs := IterMap(VecOf("a", "bb", "ccc").Iter(), fn)
	got := IntactTo(pairs, Dict_[int, string])
	if !maps.Equal(got, Dict[int, string]{1: "a", 2: "bb", 3: "ccc"}) {
		t.Errorf("KeyOf dict = %v", got)
	}
}

func TestIterFromDictAndSet(t *testing.T) {
	d := DictOf(KV_("a", 1), KV_("b", 2))
	sum := Reduce(d.Iter(), 0, func(acc int, kv KV[string, int]) int { return acc + kv.V })
	if sum != 3 {
		t.Errorf("Dict Iter reduce = %d", sum)
	}
	s := SetOf(1, 2, 3)
	if v := IntactTo(s.Iter(), Vec_[int]); v.Len() != 3 {
		t.Errorf("Set Iter collect = %v", v)
	}
	if d.Iter().Len() != 2 || d.Iter().Empty() {
		t.Errorf("Dict Iter meta len=%d", d.Iter().Len())
	}
}
