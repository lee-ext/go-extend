package test

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"unsafe"

	. "github.com/lee-ext/go-extend/ext"
)

func TestIterStorageSize(t *testing.T) {
	// Source validation must not add per-instance metadata to every iterator.
	if got, want := unsafe.Sizeof(Iter[int]{}), unsafe.Sizeof(Iterator[int](nil)); got != want {
		t.Fatalf("Iter size = %d, want source interface size %d", got, want)
	}
}

func TestIterPipeline(t *testing.T) {
	groups := VecOf(VecOf(0, 1, 2, 3, 4, 5), VecOf(5, 6, 7, 8, 9))
	flat := IterFlatMap(groups.Iter(), func(v Vec[int]) Vec[int] { return v })
	values := IterFilterMap(flat, func(i int) Opt[int] {
		if i > 0 {
			return Some(i + 1)
		}
		return None[int]()
	})
	evens := values.Filter(func(i int) bool { return i%2 == 0 })
	pairs := IterMap(evens, KeyOf(func(i int) int { return i }))
	got := IntactTo(pairs, MDict_[int, int])
	want := MDict[int, int]{2: {2}, 4: {4}, 6: {6, 6}, 8: {8}, 10: {10}}
	if !maps.EqualFunc(got, want, func(a, b Vec[int]) bool { return slices.Equal(a, b) }) {
		t.Fatalf("pipeline = %v, want %v", got, want)
	}
}

func TestIterShortCircuit(t *testing.T) {
	for _, kind := range []string{"map", "filter", "filterMap", "flatMap", "flatten", "eager"} {
		for stop := 1; stop <= 4; stop++ {
			t.Run(fmt.Sprintf("%s/stop%d", kind, stop), func(t *testing.T) {
				calls := 0
				base := VecOf(0, 1, 2, 3, 4, 5, 6, 7).Iter()
				var it Iter[int]
				switch kind {
				case "map":
					it = IterMap(VecOf(0, 2, 4, 6).Iter(), func(v int) int { calls++; return v })
				case "filter":
					it = base.Filter(func(v int) bool { calls++; return v%2 == 0 })
				case "filterMap":
					it = IterFilterMap(base, func(v int) Opt[int] { calls++; return Opt_(v, v%2 == 0) })
				case "flatMap":
					it = IterFlatMap(VecOf(0, 4, 8).Iter(), func(v int) Vec[int] { calls++; return VecOf(v, v+2) })
				case "flatten":
					it = IterFlatten(VecOf(Vec[int]{}, VecOf(0, 2), Vec[int]{}, VecOf(4, 6), VecOf(8)).Iter())
				case "eager":
					it = IterFlatMapEager(VecOf(0, 4, 8).Iter(), func(v int) Vec[int] { calls++; return VecOf(v, v+2) })
				}
				var got []int
				if it.ForEachWhile(func(v int) bool { got = append(got, v); return len(got) < stop }) {
					t.Fatal("ForEachWhile returned true after early stop")
				}
				want := []int{0, 2, 4, 6}[:stop]
				if !slices.Equal(got, want) {
					t.Fatalf("yielded %v, want %v", got, want)
				}
				wantCalls := map[string]int{"map": stop, "filter": 2*stop - 1, "filterMap": 2*stop - 1, "flatMap": (stop + 1) / 2, "flatten": 0, "eager": 3}[kind]
				if calls != wantCalls {
					t.Fatalf("callback calls = %d, want %d", calls, wantCalls)
				}
				if !it.ForEachWhile(func(int) bool { return true }) {
					t.Fatal("ForEachWhile returned false after full traversal")
				}
			})
		}
	}
}

func TestIterRepeatabilityAndLaziness(t *testing.T) {
	calls := 0
	doubled := IterMap(VecOf(1, 2, 3).Iter(), func(v int) int { calls++; return v * 2 })
	filtered := doubled.Filter(func(v int) bool { return v > 2 })
	it := IterFilterMap(filtered, func(v int) Opt[string] { return Some(fmt.Sprint(v)) })
	// Metadata is a source-based estimate, and must not evaluate lazy callbacks.
	_ = it.Len()
	_ = it.Empty()
	if calls != 0 {
		t.Fatal("construction/metadata evaluated lazy pipeline")
	}
	for pass := 1; pass <= 3; pass++ {
		got := IntactTo(it, Vec_[string])
		if !slices.Equal(got, []string{"4", "6"}) || calls != pass*3 {
			t.Fatalf("pass %d: got %v, calls %d", pass, got, calls)
		}
		got[0] = "changed" // Collections must have independent storage.
	}
}

func TestIterEmptyPipelines(t *testing.T) {
	unexpected := func(int) int { t.Fatal("callback on empty source"); return 0 }
	empty := Vec[int]{}.Iter()
	for name, it := range map[string]Iter[int]{
		"map":           IterMap(empty, unexpected),
		"filter":        empty.Filter(func(v int) bool { unexpected(v); return true }),
		"filterMap":     IterFilterMap(empty, func(v int) Opt[int] { return Some(unexpected(v)) }),
		"flatMap":       IterFlatMap(empty, func(v int) Vec[int] { return VecOf(unexpected(v)) }),
		"eager":         IterFlatMapEager(empty, func(v int) Vec[int] { return VecOf(unexpected(v)) }),
		"flatten":       IterFlatten(VecOf(Vec[int](nil), Vec[int]{}).Iter()),
		"allFiltered":   VecOf(1, 2).Iter().Filter(func(int) bool { return false }),
		"allNone":       IterFilterMap(VecOf(1, 2).Iter(), func(int) Opt[int] { return None[int]() }),
		"allInnerEmpty": IterFlatMap(VecOf(1, 2).Iter(), func(int) Vec[int] { return nil }),
	} {
		t.Run(name, func(t *testing.T) {
			if got := IntactTo(it, Vec_[int]); len(got) != 0 {
				t.Fatalf("IntactTo = %v", got)
			}
			it.ForEach(func(v int) { unexpected(v) })
			if !it.ForEachWhile(func(v int) bool { unexpected(v); return false }) {
				t.Fatal("empty ForEachWhile returned false")
			}
			if got := Reduce(it, 42, func(acc, v int) int { return unexpected(v) }); got != 42 {
				t.Fatalf("empty Reduce = %d, want seed 42", got)
			}
		})
	}
}

func TestIterFlattenRetainsSource(t *testing.T) {
	groups := VecOf(VecOf(1, 2), VecOf(3))
	flat := IterFlatten(groups.Iter())
	// Traversal observes any replacement in the shared outer collection.
	groups[0] = VecOf(4, 5)
	if got := IntactTo(flat, Vec_[int]); !slices.Equal(got, []int{4, 5, 3}) {
		t.Fatalf("IterFlatten cached outer collection: %v", got)
	}
	calls := 0
	it := IterFlatten(IterMap(VecOf(1, 2, 3).Iter(), func(v int) Vec[int] {
		calls++
		return VecOf(v)
	}))
	if calls != 3 {
		t.Fatalf("measurement calls = %d, want 3", calls)
	}
	if got := IntactTo(it, Vec_[int]); !slices.Equal(got, []int{1, 2, 3}) || calls != 6 {
		t.Fatalf("IterFlatten = %v, outer callback calls = %d, want 6", got, calls)
	}
}

func TestIterFlattenEmptyUsesLiveSource(t *testing.T) {
	groups := VecOf(Vec[int]{})
	calls := 0
	flat := IterFlatten(IterMap(groups.Iter(), func(group Vec[int]) Vec[int] {
		calls++
		return group
	}))
	groups[0] = VecOf(3)
	if empty := flat.Empty(); empty || calls != 1 {
		t.Fatalf("IterFlatten.Empty = %v with %d callback calls, want false and 1", empty, calls)
	}
	if got := IntactTo(flat, Vec_[int]); !slices.Equal(got, []int{3}) {
		t.Fatalf("IterFlatten = %v, want [3]", got)
	}

	inner := Deque_[int](0)
	eager := IterFlatMapEager(VecOf(0).Iter(), func(int) Deque[int] { return inner })
	inner.PushBack(4)
	if eager.Empty() {
		t.Fatal("IterFlatMapEager.Empty must not use the old length hint")
	}
	if got := IntactTo(eager, Vec_[int]); !slices.Equal(got, []int{4}) {
		t.Fatalf("IterFlatMapEager = %v, want [4]", got)
	}
}

func checkIterAgainstLoop(t *testing.T, data []byte) {
	t.Helper()
	src := VecInit(len(data), func(i int) int { return int(int8(data[i])) })
	var want []int
	for _, v := range src {
		if v%3 != 0 {
			for _, x := range []int{v, -v} {
				if x >= 0 {
					want = append(want, x*2+1)
				}
			}
		}
	}
	filtered := src.Iter().Filter(func(v int) bool { return v%3 != 0 })
	pairs := IterFlatMap(filtered, func(v int) Vec[int] { return VecOf(v, -v) })
	it := IterFilterMap(pairs, func(v int) Opt[int] { return Opt_(v*2+1, v >= 0) })
	if got := IntactTo(it, Vec_[int]); !slices.Equal(got, want) {
		t.Fatalf("pipeline(%v) = %v, want %v", data, got, want)
	}
	groups := IterMap(src.Iter(), func(v int) Vec[int] {
		if v%3 == 0 {
			return nil
		}
		return VecOf(v, -v)
	})
	identity := func(v Vec[int]) Vec[int] { return v }
	lazy := IntactTo(IterFlatMap(groups, identity), Vec_[int])
	eager := IntactTo(IterFlatMapEager(groups, identity), Vec_[int])
	flat := IntactTo(IterFlatten(groups), Vec_[int])
	if !slices.Equal(lazy, eager) || !slices.Equal(lazy, flat) {
		t.Fatalf("flatten variants differ: lazy=%v eager=%v flatten=%v", lazy, eager, flat)
	}
	wantSum := 17
	for _, v := range want {
		wantSum += v
	}
	if got := Reduce(it, 17, func(acc, v int) int { return acc + v }); got != wantSum {
		t.Fatalf("Reduce = %d, want %d", got, wantSum)
	}
}

func TestIterDifferential(t *testing.T) {
	for _, n := range []int{0, 1, 7, 8, 9, 31, 32, 33, 255, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(i * 37)
			}
			checkIterAgainstLoop(t, data)
		})
	}
}

func FuzzIterPipeline(f *testing.F) {
	for _, seed := range [][]byte{nil, {0}, {1, 2, 3, 127, 128, 255}, {3, 6, 9}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4096 {
			t.Skip()
		}
		checkIterAgainstLoop(t, data)
	})
}

func TestForEachWhileReturnValues(t *testing.T) {
	check := func(name string, full, early bool) {
		t.Helper()
		if !full {
			t.Errorf("%s: full ForEachWhile returned false", name)
		}
		if early {
			t.Errorf("%s: early-stop ForEachWhile returned true", name)
		}
	}

	v := VecOf(1, 2, 3)
	check("Vec", v.ForEachWhile(func(int) bool { return true }), v.ForEachWhile(func(int) bool { return false }))
	rv := v.ToReverse()
	check("RevVec", rv.ForEachWhile(func(int) bool { return true }), rv.ForEachWhile(func(int) bool { return false }))
	iv := v.ToIndexed()
	check("IdxVec", iv.ForEachWhile(func(KV[int, int]) bool { return true }), iv.ForEachWhile(func(KV[int, int]) bool { return false }))

	cv := CmpVecOf(1, 2, 3)
	check("CmpVec", cv.ForEachWhile(func(int) bool { return true }), cv.ForEachWhile(func(int) bool { return false }))

	dqEmpty := Deque_[int](4)
	if !dqEmpty.ForEachWhile(func(int) bool { return false }) {
		t.Error("empty Deque.ForEachWhile returned false")
	}
	dq := DequeOf(1, 2, 3)
	check("Deque", dq.ForEachWhile(func(int) bool { return true }), dq.ForEachWhile(func(int) bool { return false }))
	dqWrap := Deque_[int](4)
	dqWrap.PushBack(1)
	dqWrap.PushBack(2)
	dqWrap.PushFront(0)
	check("DequeWrap", dqWrap.ForEachWhile(func(int) bool { return true }), dqWrap.ForEachWhile(func(int) bool { return false }))

	d := DictOf(KV_("a", 1), KV_("b", 2))
	check("Dict", d.ForEachWhile(func(KV[string, int]) bool { return true }), d.ForEachWhile(func(KV[string, int]) bool { return false }))

	md := MDictOf(KV_("a", VecOf(1)), KV_("b", VecOf(2)))
	check("MDict", md.ForEachWhile(func(KV[string, Vec[int]]) bool { return true }), md.ForEachWhile(func(KV[string, Vec[int]]) bool { return false }))

	s := SetOf(1, 2, 3)
	check("Set", s.ForEachWhile(func(int) bool { return true }), s.ForEachWhile(func(int) bool { return false }))

	m2 := VecM2_(VecOf(1, 2), VecOf("a", "b"))
	check("VecM2", m2.ForEachWhile(func(T2[int, string]) bool { return true }), m2.ForEachWhile(func(T2[int, string]) bool { return false }))

	m3 := VecM3_(VecOf(1, 2), VecOf("a", "b"), VecOf(true, false))
	check("VecM3", m3.ForEachWhile(func(T3[int, string, bool]) bool { return true }), m3.ForEachWhile(func(T3[int, string, bool]) bool { return false }))

	b := Bytes{1, 2, 3}
	check("Bytes", b.ForEachWhile(func(byte) bool { return true }), b.ForEachWhile(func(byte) bool { return false }))
}

func TestIterFlattenForEachWhileAllocs(t *testing.T) {
	makeGroups := func(n int) Vec[Vec[int]] {
		return VecInit(n, func(i int) Vec[int] { return VecOf(i, i+1) })
	}
	smallGroups := makeGroups(8)
	largeGroups := makeGroups(256)

	smallFlatten := IterFlatten(smallGroups.Iter())
	largeFlatten := IterFlatten(largeGroups.Iter())

	smallFlatMap := IterFlatMap(smallGroups.Iter(), func(v Vec[int]) Vec[int] { return v })
	largeFlatMap := IterFlatMap(largeGroups.Iter(), func(v Vec[int]) Vec[int] { return v })

	sum := 0
	fn := func(v int) bool {
		sum += v
		return true
	}

	smallFlattenAllocs := testing.AllocsPerRun(50, func() { smallFlatten.ForEachWhile(fn) })
	largeFlattenAllocs := testing.AllocsPerRun(50, func() { largeFlatten.ForEachWhile(fn) })
	if smallFlattenAllocs != largeFlattenAllocs || largeFlattenAllocs > 2 {
		t.Fatalf("IterFlatten.ForEachWhile allocs: small=%.0f large=%.0f, want O(1) <= 2", smallFlattenAllocs, largeFlattenAllocs)
	}

	smallFlatMapAllocs := testing.AllocsPerRun(50, func() { smallFlatMap.ForEachWhile(fn) })
	largeFlatMapAllocs := testing.AllocsPerRun(50, func() { largeFlatMap.ForEachWhile(fn) })
	if smallFlatMapAllocs != largeFlatMapAllocs || largeFlatMapAllocs > 2 {
		t.Fatalf("IterFlatMap.ForEachWhile allocs: small=%.0f large=%.0f, want O(1) <= 2", smallFlatMapAllocs, largeFlatMapAllocs)
	}
	if sum == 0 {
		t.Fatal("unexpected zero sum")
	}
}

func TestZeroValueIter(t *testing.T) {
	var zero Iter[int]
	if !zero.Empty() || zero.Len() != 0 {
		t.Fatalf("zero Iter meta empty=%v len=%d", zero.Empty(), zero.Len())
	}
	zero.ForEach(func(int) { t.Fatal("unexpected callback on zero Iter") })
	if !zero.ForEachWhile(func(int) bool { t.Fatal("unexpected callback on zero Iter"); return false }) {
		t.Fatal("zero Iter.ForEachWhile returned false")
	}
	mapped := IterMap(zero, func(x int) int { return x * 2 })
	filtered := mapped.Filter(func(int) bool { return true })
	fmap := IterFilterMap(filtered, func(x int) Opt[int] { return Some(x) })
	flat := IterFlatMap(fmap, func(x int) Vec[int] { return VecOf(x) })
	eager := IterFlatMapEager(flat, func(x int) Vec[int] { return VecOf(x) })
	if got := IntactTo(eager, Vec_[int]); len(got) != 0 {
		t.Fatalf("zero Iter chain = %v", got)
	}
	if got := Reduce(zero, 7, func(acc, v int) int { return acc + v }); got != 7 {
		t.Fatalf("zero Iter Reduce = %d, want 7", got)
	}

	var zeroGroups Iter[Vec[int]]
	if got := IntactTo(IterFlatten(zeroGroups), Vec_[int]); len(got) != 0 {
		t.Fatalf("zero IterFlatten = %v", got)
	}
}
