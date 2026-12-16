package test

import (
	"math"
	"slices"
	"strconv"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestGenFuncBasics(t *testing.T) {
	var zero Gen[int]
	if !zero.Empty() || zero.Len() != 0 || zero.First().IsSome() || zero.Last().IsSome() || zero.Get(0).IsSome() || !zero.ToVec().Empty() {
		t.Fatal("zero Gen must be empty")
	}
	zero.ForEach(func(int) { t.Error("zero Gen ForEach called") })
	if !zero.ForEachWhile(func(int) bool { return false }) {
		t.Error("zero Gen ForEachWhile should return true")
	}
	if !zero.Reverse().Empty() || !zero.Take(3).Empty() || !zero.Skip(1).Empty() {
		t.Error("zero Gen views must stay empty")
	}

	if g := Gen_[int](nil, 0); !g.Empty() || g.Len() != 0 {
		t.Fatalf("Gen_(nil, 0) = len %d", g.Len())
	}
	if g := Gen_[int](nil, -5); !g.Empty() || g.Len() != 0 {
		t.Fatalf("Gen_(nil, -5) = len %d", g.Len())
	}
	if !panics(func() { Gen_[int](nil, 1) }) {
		t.Error("Gen_(nil, 1) should panic")
	}

	calls := 0
	g := Gen_(func(i int) int {
		calls++
		return i * i
	}, 5)
	if calls != 0 {
		t.Fatalf("Gen_ must be lazy, got %d calls", calls)
	}
	if g.Len() != 5 || g.Empty() {
		t.Fatalf("Gen_ len=%d empty=%v", g.Len(), g.Empty())
	}
	if g.First().Get() != 0 || g.Last().Get() != 16 || g.Get(3).Get() != 9 || g.Get(-1).IsSome() || g.Get(5).IsSome() {
		t.Error("Gen_ accessors mismatch")
	}
	if !slices.Equal(g.ToVec(), VecOf(0, 1, 4, 9, 16)) {
		t.Errorf("Gen_.ToVec = %v", g.ToVec())
	}

	// Works with lazy Iter pipeline and eager helpers
	got := g.Iter().
		Filter(func(x int) bool { return x%2 == 0 }).
		Map(strconv.Itoa).
		Collect(Vec_[string])
	if !slices.Equal(got, VecOf("0", "4", "16")) {
		t.Errorf("Gen_.Iter pipeline = %v", got)
	}
	if sum := g.Iter().Reduce(0, func(acc, x int) int { return acc + x }); sum != 30 {
		t.Errorf("Gen_.Iter Reduce = %d", sum)
	}

	// ForEachWhile early stop + ToSeq / ToSeq2
	stopped := 0
	if g.ForEachWhile(func(x int) bool { stopped++; return x < 4 }) {
		t.Error("ForEachWhile early stop should return false")
	}
	if stopped != 3 {
		t.Errorf("ForEachWhile stopped = %d", stopped)
	}
	if seq := slices.Collect(g.ToSeq()); !slices.Equal(seq, []int{0, 1, 4, 9, 16}) {
		t.Errorf("ToSeq = %v", seq)
	}
	var seq2 []KV[int, int]
	for i, v := range g.ToSeq2() {
		seq2 = append(seq2, KV_(i, v))
		if i == 1 {
			break
		}
	}
	if !slices.Equal(seq2, []KV[int, int]{KV_(0, 0), KV_(1, 1)}) {
		t.Errorf("ToSeq2 early stop = %v", seq2)
	}
}

func TestGenViews(t *testing.T) {
	g := Range(1, 6) // 1, 2, 3, 4, 5
	if !slices.Equal(g.Reverse().ToVec(), VecOf(5, 4, 3, 2, 1)) {
		t.Errorf("Reverse = %v", g.Reverse().ToVec())
	}
	if !slices.Equal(g.Take(3).ToVec(), VecOf(1, 2, 3)) {
		t.Errorf("Take(3) = %v", g.Take(3).ToVec())
	}
	if !slices.Equal(g.Take(10).ToVec(), VecOf(1, 2, 3, 4, 5)) || !g.Take(0).Empty() || !g.Take(-1).Empty() {
		t.Error("Take edge cases failed")
	}
	if !slices.Equal(g.Skip(2).ToVec(), VecOf(3, 4, 5)) {
		t.Errorf("Skip(2) = %v", g.Skip(2).ToVec())
	}
	if !slices.Equal(g.Skip(0).ToVec(), VecOf(1, 2, 3, 4, 5)) || !slices.Equal(g.Skip(-1).ToVec(), VecOf(1, 2, 3, 4, 5)) || !g.Skip(5).Empty() || !g.Skip(10).Empty() {
		t.Error("Skip edge cases failed")
	}
	if !slices.Equal(g.Skip(1).Take(3).Reverse().ToVec(), VecOf(4, 3, 2)) {
		t.Errorf("chained Skip/Take/Reverse = %v", g.Skip(1).Take(3).Reverse().ToVec())
	}
}

func TestRangeIntegers(t *testing.T) {
	// 0 args: empty
	if g := Range[int](); !g.Empty() || g.Len() != 0 {
		t.Errorf("Range() = len %d", g.Len())
	}
	// 1 arg: [0, end) with step = 1
	if got := Range(5).ToVec(); !slices.Equal(got, VecOf(0, 1, 2, 3, 4)) {
		t.Errorf("Range(5) = %v", got)
	}
	if !Range(0).Empty() || !Range(-3).Empty() {
		t.Error("Range(0) and Range(-3) should be empty")
	}
	// 2 args: default step = 1
	if got := Range(0, 5).ToVec(); !slices.Equal(got, VecOf(0, 1, 2, 3, 4)) {
		t.Errorf("Range(0, 5) = %v", got)
	}
	// Explicit positive step
	if got := Range(0, 10, 3).ToVec(); !slices.Equal(got, VecOf(0, 3, 6, 9)) {
		t.Errorf("Range(0, 10, 3) = %v", got)
	}
	if got := Range(0, 9, 3).ToVec(); !slices.Equal(got, VecOf(0, 3, 6)) {
		t.Errorf("Range(0, 9, 3) = %v", got)
	}
	// Negative step
	if got := Range(10, 0, -3).ToVec(); !slices.Equal(got, VecOf(10, 7, 4, 1)) {
		t.Errorf("Range(10, 0, -3) = %v", got)
	}
	if got := Range(9, 0, -3).ToVec(); !slices.Equal(got, VecOf(9, 6, 3)) {
		t.Errorf("Range(9, 0, -3) = %v", got)
	}
	// Empty ranges
	if !Range(5, 5).Empty() || !Range(5, 2, 1).Empty() || !Range(2, 5, -1).Empty() {
		t.Error("direction-mismatched ranges should be empty")
	}

	// Same Gen[int] type returned by both Range and Gen_
	var generators Vec[Gen[int]]
	generators.Append(Range(0, 3))
	generators.Append(Gen_(func(i int) int { return i + 10 }, 2))
	if flat := Flatten(generators); !slices.Equal(flat, VecOf(0, 1, 2, 10, 11)) {
		t.Errorf("unified Gen[int] Flatten = %v", flat)
	}

	// Narrow signed and unsigned types across sign/overflow boundaries
	if got := Range(int8(-100), int8(100), int8(50)).ToVec(); !slices.Equal(got, VecOf[int8](-100, -50, 0, 50)) {
		t.Errorf("int8 Range = %v", got)
	}
	if got := Range(int8(100), int8(-100), int8(-128)).ToVec(); !slices.Equal(got, VecOf[int8](100, -28)) {
		t.Errorf("int8 MinInt8 step Range = %v", got)
	}
	if got := Range(uint8(250), uint8(255), uint8(2)).ToVec(); !slices.Equal(got, VecOf[uint8](250, 252, 254)) {
		t.Errorf("uint8 Range = %v", got)
	}
	if got := Range(int64(math.MinInt64), int64(math.MaxInt64), int64(math.MaxInt64)).ToVec(); !slices.Equal(got, VecOf[int64](math.MinInt64, -1, math.MaxInt64-1)) {
		t.Errorf("int64 extreme Range = %v", got)
	}

	// Defined integer type
	type myInt int
	if got := Range(myInt(1), myInt(6), myInt(2)).ToVec(); !slices.Equal(got, VecOf[myInt](1, 3, 5)) {
		t.Errorf("defined int Range = %v", got)
	}

	// Extra args beyond 3 are ignored
	if got := Range(0, 6, 2, 99, 100).ToVec(); !slices.Equal(got, VecOf(0, 2, 4)) {
		t.Errorf("Range with >3 args = %v", got)
	}

	// Error panics
	if !panics(func() { Range(0, 5, 0) }) {
		t.Error("Range with step=0 should panic")
	}
	if !panics(func() { Range(uint64(0), uint64(math.MaxUint64), uint64(1)) }) {
		t.Error("uint64 Range overflowing int count should panic")
	}
	if !panics(func() { Range(int64(math.MaxInt64), int64(math.MinInt64), int64(-1)) }) {
		t.Error("negative int64 Range overflowing int count should panic")
	}
}

func TestRangeFloats(t *testing.T) {
	if got := Range(0.0, 1.0, 0.25).ToVec(); !slices.Equal(got, VecOf(0.0, 0.25, 0.5, 0.75)) {
		t.Errorf("float64 Range = %v", got)
	}
	if got := Range(1.0, 0.0, -0.25).ToVec(); !slices.Equal(got, VecOf(1.0, 0.75, 0.5, 0.25)) {
		t.Errorf("float64 negative Range = %v", got)
	}
	if got := Range(0.0, 0.3, 0.1).ToVec(); len(got) != 3 || got[2] >= 0.3 {
		t.Errorf("float64 0..0.3 step 0.1 = %v", got)
	}
	if !Range(1.0, 1.0, 0.5).Empty() || !Range(2.0, 1.0, 0.5).Empty() || !Range(1.0, 2.0, -0.5).Empty() {
		t.Error("empty float ranges should be empty")
	}

	type myFloat float32
	if got := Range(myFloat(0), myFloat(1), myFloat(0.5)).ToVec(); !slices.Equal(got, VecOf[myFloat](0, 0.5)) {
		t.Errorf("defined float32 Range = %v", got)
	}

	for _, bad := range []func(){
		func() { Range(math.NaN(), 1.0, 0.5) },
		func() { Range(0.0, math.Inf(1), 0.5) },
		func() { Range(0.0, 1.0, math.Inf(-1)) },
		func() { Range(0.0, 1.0, 0.0) },
		func() { Range(0.0, 1e30, 1.0) },
	} {
		if !panics(bad) {
			t.Error("invalid float Range should panic")
		}
	}
}
