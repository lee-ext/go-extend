package test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestFunc(t *testing.T) {
	vec0 := VecOf[int64](5, 4, 3, 2, 1)
	fmt.Printf("vec0: %v\n", vec0)

	vec1 := Map(vec0, func(t int64) float64 {
		return float64(t) * 10
	})
	fmt.Printf("vec1: %v\n", vec1)

	if v := VecOf(50.0, 40.0, 30.0, 20.0, 10.0); !slices.Equal(vec1, v) {
		t.Errorf("result is %v, expected %v", vec1, v)
	}

	set0 := IntactTo(vec0, Set_[int64])
	fmt.Printf("set0: %v\n", set0)

	if !set0.Contains(5) {
		t.Errorf("%v should contain 5", set0)
	}

	dict0 := IntactTo(vec0.ToIndexed(), Dict_[int, int64])
	fmt.Printf("dict0: %v\n", dict0)

	if d := map[int]int64{0: 5, 1: 4, 2: 3, 3: 2, 4: 1}; !maps.Equal(dict0, d) {
		t.Errorf("result is %v, expected %v", dict0, d)
	}

	vec3 := IntactTo(vec0.ToReverse(), Vec_[int64])
	fmt.Printf("vec3: %v\n", vec3)

	if v := VecOf[int64](1, 2, 3, 4, 5); !slices.Equal(vec3, v) {
		t.Errorf("result is %v, expected %v", vec3, v)
	}

	dict1 := MapTo(vec0, func(t int64) KV[int64, string] {
		return KV_(t, fmt.Sprintf("num:%d", t))
	}, Dict_[int64, string])
	fmt.Printf("dict1: %v\n", dict1)

	if d := map[int64]string{5: "num:5", 4: "num:4", 3: "num:3", 2: "num:2", 1: "num:1"}; //
	!maps.Equal(dict1, d) {
		t.Errorf("result is %v, expected %v", dict1, d)
	}

	group := VecOf(VecOf(1, 2, 3), VecOf(4, 5, 6), VecOf(7, 8, 9))
	vec4 := Flatten[int](group)
	fmt.Printf("vec4: %v\n", vec4)

	if v := VecOf(1, 2, 3, 4, 5, 6, 7, 8, 9); !slices.Equal(vec4, v) {
		t.Errorf("result is %v, expected %v", vec3, v)
	}

	deque0 := FlattenTo(group, Deque_[int])
	fmt.Printf("deque0: %v\n", deque0)

	if v := VecOf(1, 2, 3, 4, 5, 6, 7, 8, 9); !slices.Equal(deque0.ToVec(), v) {
		t.Errorf("result is %v, expected %v", deque0, v)
	}

	group1 := VecOf("hello", " ", "world")
	vec5 := FlatMap(group1, StrCastBytes)
	fmt.Printf("vec5 to str: %v\n", string(vec5))

	if v := VecOf[byte]('h', 'e', 'l', 'l', 'o', ' ', 'w', 'o', 'r', 'l', 'd'); //
	!slices.Equal(vec5, v) {
		t.Errorf("result is %v, expected %v", vec5, v)
	}

	set1 := FlatMapTo(group1, StrCastBytes, Set_[byte])
	fmt.Printf("set1: %v\n", set1)

	if s := SetOf[byte]('h', 'e', 'l', 'l', 'o', ' ', 'w', 'o', 'r', 'l', 'd'); //
	!maps.Equal(set1, s) {
		t.Errorf("result is %v, expected %v", set1, s)
	}

	vec6 := Filter(vec0, func(t int64) bool {
		return t > 2
	})
	fmt.Printf("vec6: %v\n", vec6)

	if v := VecOf[int64](5, 4, 3); !slices.Equal(vec6, v) {
		t.Errorf("result is %v, expected %v", vec6, v)
	}

	deque1 := FilterTo(vec0, func(t int64) bool {
		return t > 2
	}, Deque_[int64])
	fmt.Printf("deque1: %v\n", deque1)

	if v := VecOf[int64](5, 4, 3); !slices.Equal(deque1.ToVec(), v) {
		t.Errorf("result is %v, expected %v", deque1, v)
	}

	ptrVec := Map(vec0,
		func(t int64) *int64 {
			if t == 3 {
				return nil
			}
			return &t
		})

	vec7 := FilterMap(ptrVec, PtrToOpt)
	fmt.Printf("vec7: %v\n", vec7)

	if v := VecOf[int64](5, 4, 2, 1); !slices.Equal(vec7, v) {
		t.Errorf("result is %v, expected %v", vec7, v)
	}

	set2 := FilterMapTo(ptrVec, PtrToOpt, Set_[int64])
	fmt.Printf("set2: %v\n", set2)

	if s := SetOf[int64](5, 4, 2, 1); !maps.Equal(set2, s) {
		t.Errorf("result is %v, expected %v", set2, s)
	}

	sum := Reduce(vec0, 0, func(l int64, r int64) int64 {
		return l + r
	})
	fmt.Printf("sum: %v\n", sum)

	if s := int64(1 + 2 + 3 + 4 + 5); sum != s {
		t.Errorf("result is %v, expected %v", sum, s)
	}

	type Student struct {
		Id   int
		Name string
		Age  int
	}

	stuVec := VecOf(Student{
		Id:   1,
		Name: "Tom",
		Age:  15,
	}, Student{
		Id:   2,
		Name: "Jerry",
		Age:  15,
	}, Student{
		Id:   3,
		Name: "Spike",
		Age:  20,
	})

	stuDict0 := ToDict(stuVec, func(t Student) int {
		return t.Id
	})
	fmt.Printf("stuDict0: %v\n", stuDict0)

	if d := map[int]Student{1: {
		Id:   1,
		Name: "Tom",
		Age:  15,
	}, 2: {
		Id:   2,
		Name: "Jerry",
		Age:  15,
	}, 3: {
		Id:   3,
		Name: "Spike",
		Age:  20,
	}}; //
	!maps.Equal(stuDict0, d) {
		t.Errorf("result is %v, expected %v", stuDict0, d)
	}

	stuDict1 := VToDict(stuVec, func(t Student) (int, string) {
		return t.Id, t.Name
	})
	fmt.Printf("stuDict1: %v\n", stuDict1)

	if d := map[int]string{1: "Tom", 2: "Jerry", 3: "Spike"}; //
	!maps.Equal(stuDict1, d) {
		t.Errorf("result is %v, expected %v", stuDict1, d)
	}

	stuGroup0 := VGroupBy(stuVec, func(t Student) (int, string) {
		return t.Age, t.Name
	})
	fmt.Printf("stuGroup0: %v\n", stuGroup0)

	if g := map[int]Vec[string]{15: VecOf("Tom", "Jerry"), 20: VecOf("Spike")}; //
	!maps.EqualFunc(stuGroup0, g, slices.Equal[Vec[string]]) {
		t.Errorf("result is %v, expected %v", stuGroup0, g)
	}
}

func TestFlattenAllocs(t *testing.T) {
	makeGroups := func(n int) Vec[Vec[int]] {
		return VecInit(n, func(i int) Vec[int] { return VecOf(i, i+1) })
	}
	small := makeGroups(8)
	large := makeGroups(256)

	smallFlatten := testing.AllocsPerRun(50, func() { _ = Flatten[int](small) })
	largeFlatten := testing.AllocsPerRun(50, func() { _ = Flatten[int](large) })
	if smallFlatten != largeFlatten || largeFlatten > 8 {
		t.Fatalf("Flatten allocs: small=%.0f large=%.0f, want O(1) <= 8", smallFlatten, largeFlatten)
	}

	smallFlattenTo := testing.AllocsPerRun(50, func() { _ = FlattenTo(small, Deque_[int]) })
	largeFlattenTo := testing.AllocsPerRun(50, func() { _ = FlattenTo(large, Deque_[int]) })
	if smallFlattenTo != largeFlattenTo || largeFlattenTo > 8 {
		t.Fatalf("FlattenTo allocs: small=%.0f large=%.0f, want O(1) <= 8", smallFlattenTo, largeFlattenTo)
	}

	id := func(v Vec[int]) Vec[int] { return v }
	smallFlatMap := testing.AllocsPerRun(50, func() { _ = FlatMap(small, id) })
	largeFlatMap := testing.AllocsPerRun(50, func() { _ = FlatMap(large, id) })
	if smallFlatMap != largeFlatMap || largeFlatMap > 8 {
		t.Fatalf("FlatMap allocs: small=%.0f large=%.0f, want O(1) <= 8", smallFlatMap, largeFlatMap)
	}

	smallFlatMapTo := testing.AllocsPerRun(50, func() { _ = FlatMapTo(small, id, Deque_[int]) })
	largeFlatMapTo := testing.AllocsPerRun(50, func() { _ = FlatMapTo(large, id, Deque_[int]) })
	if smallFlatMapTo != largeFlatMapTo || largeFlatMapTo > 10 {
		t.Fatalf("FlatMapTo allocs: small=%.0f large=%.0f, want O(1) <= 10", smallFlatMapTo, largeFlatMapTo)
	}
}

type negLenIter[T any] []T

func (n negLenIter[T]) ForEach(fn func(T)) {
	for _, v := range n {
		fn(v)
	}
}

func (n negLenIter[T]) ForEachWhile(fn func(T) bool) bool {
	for _, v := range n {
		if !fn(v) {
			return false
		}
	}
	return true
}

func (n negLenIter[T]) Len() int    { return -1 }
func (n negLenIter[T]) Empty() bool { return len(n) == 0 }

func TestNegativeLenHintSafe(t *testing.T) {
	src := negLenIter[int]{1, 2, 3}
	if got := Map(src, func(x int) int { return x * 2 }); !slices.Equal(got, VecOf(2, 4, 6)) {
		t.Errorf("Map(negLen) = %v", got)
	}
	if got := IntactTo(src, Vec_[int]); !slices.Equal(got, VecOf(1, 2, 3)) {
		t.Errorf("IntactTo(negLen) = %v", got)
	}
	if got := MapTo(src, func(x int) int { return x + 1 }, Vec_[int]); !slices.Equal(got, VecOf(2, 3, 4)) {
		t.Errorf("MapTo(negLen) = %v", got)
	}
	if got := FlatMap(src, func(x int) negLenIter[int] { return negLenIter[int]{x} }); !slices.Equal(got, VecOf(1, 2, 3)) {
		t.Errorf("FlatMap(negLen) = %v", got)
	}
	if got := FlatMapTo(src, func(x int) negLenIter[int] { return negLenIter[int]{x} }, Vec_[int]); !slices.Equal(got, VecOf(1, 2, 3)) {
		t.Errorf("FlatMapTo(negLen) = %v", got)
	}
	nested := negLenIter[negLenIter[int]]{{1}, {2, 3}}
	if got := Flatten[int](nested); !slices.Equal(got, VecOf(1, 2, 3)) {
		t.Errorf("Flatten(negLen) = %v", got)
	}
	if got := FlattenTo(nested, Vec_[int]); !slices.Equal(got, VecOf(1, 2, 3)) {
		t.Errorf("FlattenTo(negLen) = %v", got)
	}
	if got := ToDict(src, func(x int) int { return x }); len(got) != 3 {
		t.Errorf("ToDict(negLen) = %v", got)
	}
	if got := VToDict(src, func(x int) (int, int) { return x, x * 2 }); len(got) != 3 {
		t.Errorf("VToDict(negLen) = %v", got)
	}
	if got := GroupBy(src, func(x int) int { return x % 2 }); len(got) != 2 {
		t.Errorf("GroupBy(negLen) = %v", got)
	}
	if got := VGroupBy(src, func(x int) (int, int) { return x % 2, x }); len(got) != 2 {
		t.Errorf("VGroupBy(negLen) = %v", got)
	}
}
