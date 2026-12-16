package test

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestVecConstruct(t *testing.T) {
	if v := Vec_[int](8); v.Len() != 0 || v.Cap() != 8 {
		t.Errorf("Vec_ len=%d cap=%d", v.Len(), v.Cap())
	}
	if v := VecOf(1, 2, 3); !slices.Equal(v, Vec[int]{1, 2, 3}) {
		t.Errorf("VecOf = %v", v)
	}
	if v := VecInit[int](3); !slices.Equal(v, Vec[int]{0, 0, 0}) {
		t.Errorf("VecInit zero = %v", v)
	}
	if v := VecInit[int](3, nil); !slices.Equal(v, Vec[int]{0, 0, 0}) {
		t.Errorf("VecInit nil fn = %v", v)
	}
	if v := VecInit(3, func(i int) int { return i * i }); !slices.Equal(v, Vec[int]{0, 1, 4}) {
		t.Errorf("VecInit fn = %v", v)
	}
}

func TestVecAccess(t *testing.T) {
	v := VecOf(1, 2, 3)
	if v.Len() != 3 || v.Empty() {
		t.Fatalf("bad meta len=%d", v.Len())
	}
	if got := v.Get(1); !got.IsSome() || got.Get() != 2 {
		t.Errorf("Get(1) = %v", got)
	}
	if v.Get(3).IsSome() || v.Get(99).IsSome() {
		t.Error("out of range Get should be None")
	}
	if v.First().Get() != 1 || v.Last().Get() != 3 {
		t.Error("bad First/Last")
	}
	e := Vec[int]{}
	if !e.Empty() || e.First().IsSome() || e.Last().IsSome() || e.Pop().IsSome() {
		t.Error("empty vec should yield None")
	}
	if got := VecOf(1, 2).AppendSelf(3); !slices.Equal(got, Vec[int]{1, 2, 3}) {
		t.Errorf("AppendSelf = %v", got)
	}
}

func TestVecGetBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, tc := range []struct {
		name string
		vec  Vec[int]
	}{
		{"nil", nil},
		{"empty", Vec[int]{}},
		{"populated", VecOf(1, 2, 3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, index := range []int{-maxInt - 1, -1, tc.vec.Len(), tc.vec.Len() + 1, maxInt} {
				if got := tc.vec.Get(index); got.IsSome() {
					t.Errorf("Get(%d) = %v, want None", index, got)
				}
				if got := tc.vec.ToReverse().Get(index); got.IsSome() {
					t.Errorf("RevVec.Get(%d) = %v, want None", index, got)
				}
			}
			for index, want := range tc.vec {
				if got := tc.vec.Get(index); !got.IsSome() || got.Get() != want {
					t.Errorf("Get(%d) = %v, want %d", index, got, want)
				}
				if got := tc.vec.ToReverse().Get(tc.vec.Len() - index - 1); !got.IsSome() || got.Get() != want {
					t.Errorf("RevVec.Get(%d) = %v, want %d", tc.vec.Len()-index-1, got, want)
				}
			}
		})
	}
}

func TestVecMutate(t *testing.T) {
	v := VecOf(1, 2, 3)
	v.Append(4)
	v.Appends(5, 6)
	if !slices.Equal(v, Vec[int]{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("Append(s) = %v", v)
	}
	if got := v.Pop(); got.Get() != 6 || v.Len() != 5 {
		t.Fatalf("Pop = %v, rest = %v", got, v)
	}
	v.Insert(0, 0)
	if !slices.Equal(v, Vec[int]{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("Insert = %v", v)
	}
	v.Replace(1, 3, 9)
	if !slices.Equal(v, Vec[int]{0, 9, 3, 4, 5}) {
		t.Fatalf("Replace = %v", v)
	}
	v.RemoveAt(0)
	v.RemoveRange(1, 3)
	if !slices.Equal(v, Vec[int]{9, 5}) {
		t.Fatalf("Remove = %v", v)
	}
	v.Repeat(2)
	if !slices.Equal(v, Vec[int]{9, 5, 9, 5}) {
		t.Fatalf("Repeat = %v", v)
	}
	v.Grow(8)
	if v.Cap() < v.Len()+8 {
		t.Errorf("Grow cap=%d", v.Cap())
	}
	v.Clip()
	if v.Cap() != v.Len() {
		t.Errorf("Clip cap=%d len=%d", v.Cap(), v.Len())
	}
	v.Clear()
	if !v.Empty() || v.Cap() == 0 {
		t.Errorf("Clear len=%d cap=%d", v.Len(), v.Cap())
	}
}

func TestVecOrder(t *testing.T) {
	v := VecOf(3, 1, 2)
	v.SortFunc(cmp.Compare[int])
	if !slices.Equal(v, Vec[int]{1, 2, 3}) || !v.IsSortedFunc(cmp.Compare[int]) {
		t.Fatalf("SortFunc = %v", v)
	}
	idx, ok := v.BinarySearchFunc(2, cmp.Compare[int])
	if !ok || idx != 1 {
		t.Errorf("BinarySearchFunc = %d,%v", idx, ok)
	}
	if v.MinFunc(cmp.Compare[int]) != 1 || v.MaxFunc(cmp.Compare[int]) != 3 {
		t.Error("bad Min/Max")
	}
	if v.IndexFunc(func(i int) bool { return i == 3 }) != 2 {
		t.Error("bad IndexFunc")
	}
	if !v.ContainsFunc(func(i int) bool { return i == 2 }) {
		t.Error("bad ContainsFunc")
	}
	dup := VecOf(1, 1, 2, 2, 3)
	dup.CompactFunc(func(a, b int) bool { return a == b })
	if !slices.Equal(dup, Vec[int]{1, 2, 3}) {
		t.Errorf("CompactFunc = %v", dup)
	}
	stable := VecOf(T2_(1, "a"), T2_(1, "b"), T2_(0, "c"))
	stable.SortStableFunc(func(a, b T2[int, string]) int { return cmp.Compare(a.V0, b.V0) })
	if stable[0].V1 != "c" || stable[1].V1 != "a" || stable[2].V1 != "b" {
		t.Errorf("SortStableFunc = %v", stable)
	}
}

func TestVecCloneReverseShuffle(t *testing.T) {
	src := VecOf(1, 2, 3)
	cp := src.Clone()
	cp.Append(4)
	if src.Len() != 3 {
		t.Errorf("Clone should not alias src: %v", src)
	}
	src.Reverse()
	if !slices.Equal(src, Vec[int]{3, 2, 1}) {
		t.Errorf("Reverse = %v", src)
	}
	sh := VecInit(50, func(i int) int { return i })
	sh.Shuffle()
	sorted := sh.Clone()
	sorted.SortFunc(cmp.Compare[int])
	if !slices.Equal(sorted, VecInit(50, func(i int) int { return i })) {
		t.Error("Shuffle must keep a permutation")
	}
	if slices.Equal(sh, VecInit(50, func(i int) int { return i })) {
		t.Error("Shuffle should reorder 50 elements")
	}
}

func TestVecViews(t *testing.T) {
	v := VecOf(1, 2, 3)
	var rev []int
	v.ToReverse().ForEach(func(i int) { rev = append(rev, i) })
	if !slices.Equal(rev, []int{3, 2, 1}) {
		t.Errorf("RevVec.ForEach = %v", rev)
	}
	if got := v.ToReverse().Get(0); got.Get() != 3 {
		t.Errorf("RevVec.Get(0) = %v", got)
	}
	if v.ToReverse().Len() != 3 || v.ToReverse().Empty() {
		t.Error("bad RevVec meta")
	}
	count := 0
	v.ToReverse().ForEachWhile(func(int) bool { count++; return count < 2 })
	if count != 2 {
		t.Errorf("RevVec.ForEachWhile count = %d", count)
	}

	var pairs []KV[int, int]
	v.ToIndexed().ForEach(func(kv KV[int, int]) { pairs = append(pairs, kv) })
	if len(pairs) != 3 || pairs[2].K != 2 || pairs[2].V != 3 {
		t.Errorf("IdxVec.ForEach = %v", pairs)
	}
	stop := 0
	v.ToIndexed().ForEachWhile(func(KV[int, int]) bool { stop++; return false })
	if stop != 1 {
		t.Errorf("IdxVec.ForEachWhile stop = %d", stop)
	}
	if v.ToIndexed().Len() != 3 || v.ToIndexed().Empty() {
		t.Error("bad IdxVec meta")
	}
	if !slices.Equal(v.ToReverse().Iter().Collect(Vec_[int]), VecOf(3, 2, 1)) {
		t.Error("RevVec.Iter mismatch")
	}
	if !slices.Equal(v.ToIndexed().Iter().Collect(Vec_[KV[int, int]]), VecOf(KV_(0, 1), KV_(1, 2), KV_(2, 3))) {
		t.Error("IdxVec.Iter mismatch")
	}
	if !slices.Equal(v.D(), []int{1, 2, 3}) {
		t.Error("Vec.D mismatch")
	}
}

func TestRevVecEndpointsAndJSON(t *testing.T) {
	v := VecOf(1, 2, 3)
	rev := v.ToReverse()
	if rev.First().Get() != rev.Get(0).Get() || rev.Last().Get() != rev.Get(rev.Len()-1).Get() {
		t.Errorf("First = %v, Last = %v in reverse view", rev.First(), rev.Last())
	}
	v[1] = 9
	data, err := json.Marshal(rev)
	if err != nil || string(data) != "[3,9,1]" {
		t.Errorf("Marshal(reverse) = %s, %v", data, err)
	}
	if !slices.Equal(v, []int{1, 9, 3}) {
		t.Errorf("Marshal changed source: %v", v)
	}
	var decoded RevVec[int]
	if err := json.Unmarshal(data, &decoded); err != nil || !slices.Equal(decoded.ToVec(), []int{3, 9, 1}) {
		t.Errorf("Unmarshal(reverse) = %v, %v, want view order [3 9 1]", decoded.ToVec(), err)
	}
	if decoded.Cap() < 3 || !decoded.ContainsFunc(func(x int) bool { return x == 9 }) || decoded.ContainsFunc(func(x int) bool { return x == 2 }) {
		t.Errorf("RevVec Cap/ContainsFunc mismatch: cap=%d", decoded.Cap())
	}
	if v.ToIndexed().Cap() < 3 {
		t.Errorf("IdxVec Cap mismatch: cap=%d", v.ToIndexed().Cap())
	}
	// JSON v2 options propagation for RevVec (Marshal + Unmarshal)
	strData, err := json.Marshal(rev, json.StringifyNumbers(true))
	if err != nil || string(strData) != `["3","9","1"]` {
		t.Errorf("Marshal(reverse, StringifyNumbers) = %s, %v", strData, err)
	}
	var decodedStr RevVec[int]
	if err := json.Unmarshal(strData, &decodedStr, json.StringifyNumbers(true)); err != nil || !slices.Equal(decodedStr.ToVec(), []int{3, 9, 1}) {
		t.Errorf("Unmarshal(reverse, StringifyNumbers) = %v, %v", decodedStr.ToVec(), err)
	}
	// Byte RevVec round-trip
	revBytes := VecOf[byte](1, 2, 3).ToReverse()
	bData, err := json.Marshal(revBytes)
	if err != nil {
		t.Fatalf("Marshal(RevVec[byte]) err = %v", err)
	}
	var decodedBytes RevVec[byte]
	if err := json.Unmarshal(bData, &decodedBytes); err != nil || !slices.Equal(decodedBytes.ToVec(), []byte{3, 2, 1}) {
		t.Errorf("Unmarshal(RevVec[byte]) = %v, %v", decodedBytes.ToVec(), err)
	}
	for _, empty := range []Vec[int]{nil, {}} {
		rev := empty.ToReverse()
		if rev.First().IsSome() || rev.Last().IsSome() {
			t.Error("empty reverse view has endpoints")
		}
		data, err := json.Marshal(rev)
		if err != nil || string(data) != "[]" {
			t.Errorf("Marshal(empty reverse) = %s, %v", data, err)
		}
	}
	if err := (*RevVec[int])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`[]`))); err == nil {
		t.Error("nil RevVec UnmarshalJSONFrom should error")
	}
}

func TestRevVecSearchUsesViewOrder(t *testing.T) {
	rev := VecOf(1, 2, 3, 3, 5).ToReverse()
	if index := rev.IndexFunc(func(value int) bool { return value == 3 }); index != 1 || rev.Get(index).Get() != 3 {
		t.Errorf("IndexFunc(3) = %d, want 1", index)
	}
	if index := rev.IndexFunc(func(value int) bool { return value == 4 }); index != -1 {
		t.Errorf("IndexFunc(4) = %d, want -1", index)
	}

	descending := func(a, b int) int { return cmp.Compare(b, a) }
	if !rev.IsSortedFunc(descending) || rev.IsSortedFunc(cmp.Compare[int]) {
		t.Error("reverse view should be sorted in descending order")
	}
	for _, tc := range []struct {
		target int
		index  int
		found  bool
	}{
		{6, 0, false},
		{5, 0, true},
		{4, 1, false},
		{3, 1, true},
		{2, 3, true},
		{0, 5, false},
	} {
		index, found := rev.BinarySearchFunc(tc.target, descending)
		if index != tc.index || found != tc.found || found && rev.Get(index).Get() != tc.target {
			t.Errorf("BinarySearchFunc(%d) = %d, %t, want %d, %t", tc.target, index, found, tc.index, tc.found)
		}
	}

	var empty RevVec[int]
	if index, found := empty.BinarySearchFunc(1, descending); index != 0 || found || !empty.IsSortedFunc(descending) {
		t.Errorf("empty reverse view search = %d, %t, want 0, false with sorted view", index, found)
	}
}

func TestVecJSON(t *testing.T) {
	b, err := json.Marshal(VecOf(1, 2, 3))
	if err != nil || string(b) != "[1,2,3]" {
		t.Errorf("Marshal = %s, %v", b, err)
	}
	b, err = json.Marshal(Vec[int](nil))
	if err != nil || string(b) != "[]" {
		t.Errorf("Marshal nil = %s, %v", b, err)
	}
	var v Vec[int]
	if err := json.Unmarshal([]byte(`[4,5]`), &v); err != nil || !slices.Equal(v, Vec[int]{4, 5}) {
		t.Errorf("Unmarshal = %v, %v", v, err)
	}
	if err := json.Unmarshal([]byte(`["6","7"]`), &v, json.StringifyNumbers(true)); err != nil || !slices.Equal(v, VecOf(6, 7)) {
		t.Errorf("Unmarshal with StringifyNumbers = %v, %v", v, err)
	}
	if b, err := json.Marshal(VecOf(6, 7), json.StringifyNumbers(true)); err != nil || string(b) != `["6","7"]` {
		t.Errorf("Vec Marshal with StringifyNumbers = %s, %v", b, err)
	}
	if b, err := json.Marshal(Vec[int](nil), json.FormatNilSliceAsNull(true)); err != nil || string(b) != "null" {
		t.Errorf("Vec Marshal nil with FormatNilSliceAsNull = %s, %v", b, err)
	}
	if b, err := json.Marshal(CmpVecOf(6, 7), json.StringifyNumbers(true)); err != nil || string(b) != `["6","7"]` {
		t.Errorf("CmpVec Marshal with StringifyNumbers = %s, %v", b, err)
	}
	if b, err := json.Marshal(CmpVec[int](nil), json.FormatNilSliceAsNull(true)); err != nil || string(b) != "null" {
		t.Errorf("CmpVec Marshal nil with FormatNilSliceAsNull = %s, %v", b, err)
	}
}

func TestByteVectorsJSONRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bytes []byte
		json  string
	}{
		{"nil", nil, `""`},
		{"empty", []byte{}, `""`},
		{"nonempty", []byte{1, 2, 255}, `"AQL/"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkByteVectorJSON(t, Vec[byte](tc.bytes), tc.json)
			checkByteVectorJSON(t, CmpVec[byte](tc.bytes), tc.json)
		})
	}
}

func checkByteVectorJSON[V ~[]byte](t *testing.T, value V, want string) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil || string(data) != want {
		t.Errorf("Marshal(%T) = %s, %v, want %s", value, data, err, want)
		return
	}
	var decoded V
	if err := json.Unmarshal(data, &decoded); err != nil || !slices.Equal(decoded, value) {
		t.Errorf("Unmarshal(%T) = %v, %v, want %v", value, decoded, err, value)
	}
}

func TestByteVectorsNativeJSONv2(t *testing.T) {
	if b, err := json.Marshal(Vec[byte](nil), json.FormatNilSliceAsNull(true)); err != nil || string(b) != "null" {
		t.Errorf("Vec[byte] nil FormatNilSliceAsNull = %s, %v", b, err)
	}
	if b, err := json.Marshal(CmpVec[byte](nil), json.FormatNilSliceAsNull(true)); err != nil || string(b) != "null" {
		t.Errorf("CmpVec[byte] nil FormatNilSliceAsNull = %s, %v", b, err)
	}
	for _, raw := range []string{"[]", "[2]"} {
		vec := VecOf[byte](1)
		if err := json.Unmarshal([]byte(raw), &vec); err == nil || !slices.Equal(vec, []byte{1}) {
			t.Errorf("Vec[byte] Unmarshal(%s) = %#v, %v, want error and original value", raw, vec, err)
		}
		cmpVec := CmpVecOf[byte](1)
		if err := json.Unmarshal([]byte(raw), &cmpVec); err == nil || !slices.Equal(cmpVec, []byte{1}) {
			t.Errorf("CmpVec[byte] Unmarshal(%s) = %#v, %v, want error and original value", raw, cmpVec, err)
		}
	}
}

func TestCmpVecGetBounds(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, tc := range []struct {
		name string
		vec  CmpVec[int]
	}{
		{"nil", nil},
		{"empty", CmpVec[int]{}},
		{"populated", CmpVecOf(1, 2, 3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, index := range []int{-maxInt - 1, -1, tc.vec.Len(), tc.vec.Len() + 1, maxInt} {
				if got := tc.vec.Get(index); got.IsSome() {
					t.Errorf("Get(%d) = %v, want None", index, got)
				}
			}
			for index, want := range tc.vec {
				if got := tc.vec.Get(index); !got.IsSome() || got.Get() != want {
					t.Errorf("Get(%d) = %v, want %d", index, got, want)
				}
			}
		})
	}
}

func TestCmpVec(t *testing.T) {
	v := CmpVecOf(3, 1, 2, 2)
	v.Sort()
	if !slices.Equal(v, CmpVec[int]{1, 2, 2, 3}) || !v.IsSorted() {
		t.Fatalf("Sort = %v", v)
	}
	if v.Index(3) != 3 || !v.Contains(2) || v.Contains(9) {
		t.Error("bad Index/Contains")
	}
	if v.Min() != 1 || v.Max() != 3 {
		t.Error("bad Min/Max")
	}
	if idx, ok := v.BinarySearch(2); !ok || idx < 1 || idx > 2 {
		t.Errorf("BinarySearch = %d,%v", idx, ok)
	}
	v.Compact()
	if !slices.Equal(v, CmpVec[int]{1, 2, 3}) {
		t.Errorf("Compact = %v", v)
	}
	if got := v.Get(1).Get(); got != 2 {
		t.Errorf("Get(1) = %d", got)
	}
	if v.Get(3).IsSome() {
		t.Error("out of range Get should be None")
	}
	if v.Pop().Get() != 3 || v.Len() != 2 {
		t.Errorf("Pop = %v", v)
	}
	var rev []int
	v.ToReverse().ForEach(func(i int) { rev = append(rev, i) })
	if !slices.Equal(rev, []int{2, 1}) {
		t.Errorf("ToReverse = %v", rev)
	}
	var idxs []int
	v.ToIndexed().ForEach(func(kv KV[int, int]) { idxs = append(idxs, kv.K) })
	if !slices.Equal(idxs, []int{0, 1}) {
		t.Errorf("ToIndexed = %v", idxs)
	}
	b, err := json.Marshal(CmpVecOf(1, 2))
	if err != nil || string(b) != "[1,2]" {
		t.Errorf("Marshal = %s, %v", b, err)
	}
	if b, _ := json.Marshal(CmpVec[int](nil)); string(b) != "[]" {
		t.Errorf("Marshal nil = %s", b)
	}
	if c := CmpVecInit(2, func(i int) int { return i + 1 }); !slices.Equal(c, CmpVec[int]{1, 2}) {
		t.Errorf("CmpVecInit = %c", c)
	}
	if c := CmpVecInit[int](2, nil); !slices.Equal(c, CmpVec[int]{0, 0}) {
		t.Errorf("CmpVecInit nil fn = %v", c)
	}
	if c := CmpVec_[int](4); c.Len() != 0 || c.Cap() != 4 {
		t.Errorf("CmpVec_ len=%d cap=%d", c.Len(), c.Cap())
	}
	stableCmp := CmpVecOf(3, 1, 2)
	stableCmp.SortStableFunc(cmp.Compare[int])
	if !slices.Equal(stableCmp.D(), []int{1, 2, 3}) {
		t.Errorf("CmpVec SortStableFunc/D = %v", stableCmp)
	}
}

func TestVecMulti(t *testing.T) {
	m2 := VecM2_(VecOf(1, 2, 3), VecOf("a", "b"))
	if m2.Len() != 2 || m2.Empty() {
		t.Fatalf("VecM2 len = %d", m2.Len())
	}
	if got := m2.ToVec(); len(got) != 2 || got[1].V0 != 2 || got[1].V1 != "b" {
		t.Errorf("VecM2.ToVec = %v", got)
	}
	var sum int
	m2.ForEach(func(p T2[int, string]) { sum += p.V0 })
	if sum != 3 {
		t.Errorf("VecM2.ForEach sum = %d", sum)
	}
	n := 0
	m2.ForEachWhile(func(T2[int, string]) bool { n++; return false })
	if n != 1 {
		t.Errorf("VecM2.ForEachWhile n = %d", n)
	}
	if got := m2.Iter().Collect(Vec_[T2[int, string]]); len(got) != 2 {
		t.Errorf("VecM2.Iter collect = %v", got)
	}

	m3 := VecM3_(VecOf(1, 2), VecOf("a", "b", "c"), VecOf(1.5, 2.5))
	if m3.Len() != 2 || m3.Empty() {
		t.Fatalf("VecM3 len = %d", m3.Len())
	}
	if got := m3.ToVec(); got[0].V2 != 1.5 || got[1].V1 != "b" {
		t.Errorf("VecM3.ToVec = %v", got)
	}
	total := 0.0
	m3.ForEach(func(p T3[int, string, float64]) { total += p.V2 })
	if total != 4.0 {
		t.Errorf("VecM3.ForEach total = %v", total)
	}
	k := 0
	m3.ForEachWhile(func(T3[int, string, float64]) bool { k++; return k < 1 })
	if k != 1 {
		t.Errorf("VecM3.ForEachWhile k = %d", k)
	}
	if got := m3.Iter().Collect(Vec_[T3[int, string, float64]]); len(got) != 2 {
		t.Errorf("VecM3.Iter collect = %v", got)
	}
	if VecM2_(Vec[int]{}, VecOf("a")).Empty() != true {
		t.Error("empty VecM2 should be Empty")
	}
	// Empty VecM2..5 traversal/access
	emptyM2 := VecM2_(Vec[int]{}, VecOf("a"))
	emptyM2.ForEach(func(T2[int, string]) { t.Error("empty VecM2 ForEach called") })
	if !emptyM2.ForEachWhile(func(T2[int, string]) bool { return false }) || emptyM2.First().IsSome() || emptyM2.Last().IsSome() || len(emptyM2.ToVec()) != 0 {
		t.Error("empty VecM2 mismatch")
	}
	for range emptyM2.ToSeq2() {
		t.Error("empty VecM2 ToSeq2 yielded")
	}

	// Extended methods on VecM2 & VecM3
	v0, v1 := m2.D()
	if len(v0) != 3 || len(v1) != 2 || m2.First().Get().V0 != 1 || m2.Last().Get().V1 != "b" || m2.Get(2).IsSome() || m2.Get(-1).IsSome() {
		t.Error("VecM2 D/Get/First/Last mismatch")
	}
	if got := slices.Collect(m2.ToSeq()); len(got) != 2 || got[1] != T2_(2, "b") {
		t.Errorf("VecM2 ToSeq = %v", got)
	}
	m2Seq2Count := 0
	for i := range m2.ToSeq2() {
		m2Seq2Count++
		if i == 0 {
			break
		}
	}
	if m2Seq2Count != 1 {
		t.Errorf("VecM2 ToSeq2 stop = %d", m2Seq2Count)
	}

	u0, u1, u2 := m3.D()
	if len(u0) != 2 || len(u1) != 3 || len(u2) != 2 || m3.First().Get().V2 != 1.5 || m3.Last().Get().V1 != "b" || m3.Get(2).IsSome() {
		t.Error("VecM3 D/Get/First/Last mismatch")
	}
	if got := slices.Collect(m3.ToSeq()); len(got) != 2 || got[1] != T3_(2, "b", 2.5) {
		t.Errorf("VecM3 ToSeq = %v", got)
	}
	m3Seq2Count := 0
	for i := range m3.ToSeq2() {
		m3Seq2Count++
		if i == 0 {
			break
		}
	}
	if m3Seq2Count != 1 {
		t.Errorf("VecM3 ToSeq2 stop = %d", m3Seq2Count)
	}
	emptyM3 := VecM3_(Vec[int]{}, VecOf("a"), VecOf(1.0))
	emptyM3.ForEach(func(T3[int, string, float64]) { t.Error("empty VecM3 ForEach called") })
	if !emptyM3.ForEachWhile(func(T3[int, string, float64]) bool { return false }) || len(emptyM3.ToVec()) != 0 {
		t.Error("empty VecM3 mismatch")
	}
	for range emptyM3.ToSeq2() {
		t.Error("empty VecM3 ToSeq2 yielded")
	}

	// VecM4
	m4 := VecM4_(VecOf(1, 2, 3), VecOf("a", "b"), VecOf(true, false, true), VecOf(10.0, 20.0))
	if m4.Len() != 2 || m4.Empty() {
		t.Fatalf("VecM4 len = %d", m4.Len())
	}
	a0, a1, a2, a3 := m4.D()
	if len(a0) != 3 || len(a1) != 2 || len(a2) != 3 || len(a3) != 2 {
		t.Error("VecM4 D mismatch")
	}
	if m4.First().Get() != T4_(1, "a", true, 10.0) || m4.Last().Get() != T4_(2, "b", false, 20.0) || m4.Get(2).IsSome() || m4.Get(-1).IsSome() {
		t.Error("VecM4 First/Last/Get mismatch")
	}
	if got := m4.ToVec(); len(got) != 2 || got[1] != T4_(2, "b", false, 20.0) {
		t.Errorf("VecM4.ToVec = %v", got)
	}
	m4Sum := 0.0
	m4.ForEach(func(p T4[int, string, bool, float64]) { m4Sum += p.V3 })
	if m4Sum != 30.0 {
		t.Errorf("VecM4.ForEach sum = %v", m4Sum)
	}
	m4Stop := 0
	if m4.ForEachWhile(func(T4[int, string, bool, float64]) bool { m4Stop++; return false }) || m4Stop != 1 {
		t.Errorf("VecM4.ForEachWhile stop = %d", m4Stop)
	}
	if got := m4.Iter().Collect(Vec_[T4[int, string, bool, float64]]); len(got) != 2 {
		t.Errorf("VecM4.Iter collect = %v", got)
	}
	if got := slices.Collect(m4.ToSeq()); len(got) != 2 || got[0] != T4_(1, "a", true, 10.0) {
		t.Errorf("VecM4.ToSeq = %v", got)
	}
	m4Seq2 := 0
	for i := range m4.ToSeq2() {
		m4Seq2++
		if i == 0 {
			break
		}
	}
	if m4Seq2 != 1 {
		t.Errorf("VecM4.ToSeq2 stop = %d", m4Seq2)
	}
	emptyM4 := VecM4_(Vec[int]{}, VecOf("a"), VecOf(true), VecOf(1.0))
	emptyM4.ForEach(func(T4[int, string, bool, float64]) { t.Error("empty VecM4 ForEach called") })
	if !emptyM4.Empty() || !emptyM4.ForEachWhile(func(T4[int, string, bool, float64]) bool { return false }) || len(emptyM4.ToVec()) != 0 {
		t.Error("empty VecM4 mismatch")
	}
	for range emptyM4.ToSeq2() {
		t.Error("empty VecM4 ToSeq2 yielded")
	}

	// VecM5
	m5 := VecM5_(VecOf(1, 2), VecOf("a", "b", "c"), VecOf(true, false), VecOf(10.0, 20.0), VecOf(byte(7), byte(8)))
	if m5.Len() != 2 || m5.Empty() {
		t.Fatalf("VecM5 len = %d", m5.Len())
	}
	b0, b1, b2, b3, b4 := m5.D()
	if len(b0) != 2 || len(b1) != 3 || len(b2) != 2 || len(b3) != 2 || len(b4) != 2 {
		t.Error("VecM5 D mismatch")
	}
	if m5.First().Get() != T5_(1, "a", true, 10.0, byte(7)) || m5.Last().Get() != T5_(2, "b", false, 20.0, byte(8)) || m5.Get(2).IsSome() || m5.Get(-1).IsSome() {
		t.Error("VecM5 First/Last/Get mismatch")
	}
	if got := m5.ToVec(); len(got) != 2 || got[1] != T5_(2, "b", false, 20.0, byte(8)) {
		t.Errorf("VecM5.ToVec = %v", got)
	}
	var m5ByteSum byte
	m5.ForEach(func(p T5[int, string, bool, float64, byte]) { m5ByteSum += p.V4 })
	if m5ByteSum != 15 {
		t.Errorf("VecM5.ForEach sum = %d", m5ByteSum)
	}
	m5Stop := 0
	if m5.ForEachWhile(func(T5[int, string, bool, float64, byte]) bool { m5Stop++; return false }) || m5Stop != 1 {
		t.Errorf("VecM5.ForEachWhile stop = %d", m5Stop)
	}
	if got := m5.Iter().Collect(Vec_[T5[int, string, bool, float64, byte]]); len(got) != 2 {
		t.Errorf("VecM5.Iter collect = %v", got)
	}
	if got := slices.Collect(m5.ToSeq()); len(got) != 2 || got[0] != T5_(1, "a", true, 10.0, byte(7)) {
		t.Errorf("VecM5.ToSeq = %v", got)
	}
	m5Seq2 := 0
	for i := range m5.ToSeq2() {
		m5Seq2++
		if i == 0 {
			break
		}
	}
	if m5Seq2 != 1 {
		t.Errorf("VecM5.ToSeq2 stop = %d", m5Seq2)
	}
	emptyM5 := VecM5_(Vec[int]{}, VecOf("a"), VecOf(true), VecOf(1.0), VecOf(byte(1)))
	emptyM5.ForEach(func(T5[int, string, bool, float64, byte]) { t.Error("empty VecM5 ForEach called") })
	if !emptyM5.Empty() || !emptyM5.ForEachWhile(func(T5[int, string, bool, float64, byte]) bool { return false }) || len(emptyM5.ToVec()) != 0 {
		t.Error("empty VecM5 mismatch")
	}
	for range emptyM5.ToSeq2() {
		t.Error("empty VecM5 ToSeq2 yielded")
	}
}

func TestVecAndCmpVecExtended(t *testing.T) {
	v := VecOf(1, 2, 3, 2, 4)
	if v.LastIndexFunc(func(x int) bool { return x == 2 }) != 3 || v.LastIndexFunc(func(x int) bool { return x == 9 }) != -1 {
		t.Error("Vec.LastIndexFunc mismatch")
	}
	if !v.EqualFunc(VecOf(1, 2, 3, 2, 4), func(a, b int) bool { return a == b }) {
		t.Error("Vec.EqualFunc should be true")
	}
	if got := slices.Collect(v.ToSeq()); !slices.Equal(got, []int{1, 2, 3, 2, 4}) {
		t.Errorf("Vec.ToSeq = %v", got)
	}
	var idxSum int
	for i, val := range v.ToSeq2() {
		idxSum += i * val
	}
	if idxSum != 0*1+1*2+2*3+3*2+4*4 {
		t.Errorf("Vec.ToSeq2 sum = %d", idxSum)
	}
	if got := v.SwapRemove(1); !got.IsSome() || got.Get() != 2 || !slices.Equal(v, VecOf(1, 4, 3, 2)) {
		t.Fatalf("Vec.SwapRemove = %v, vec=%v", got, v)
	}
	if v.SwapRemove(-1).IsSome() || v.SwapRemove(v.Len()).IsSome() {
		t.Error("out of range SwapRemove should be None")
	}
	v.DeleteFunc(func(x int) bool { return x%2 == 0 })
	if !slices.Equal(v, VecOf(1, 3)) {
		t.Errorf("Vec.DeleteFunc = %v", v)
	}

	cv := CmpVecOf(1, 2, 3, 2, 4)
	if cv.LastIndex(2) != 3 || cv.LastIndex(9) != -1 {
		t.Error("CmpVec.LastIndex mismatch")
	}
	if cv.LastIndexFunc(func(x int) bool { return x == 2 }) != 3 || cv.LastIndexFunc(func(x int) bool { return x == 9 }) != -1 {
		t.Error("CmpVec.LastIndexFunc mismatch")
	}
	if !cv.Equal(CmpVecOf(1, 2, 3, 2, 4)) || cv.Equal(CmpVecOf(1, 2)) {
		t.Error("CmpVec.Equal mismatch")
	}
	if !cv.EqualFunc(CmpVecOf(1, 2, 3, 2, 4), func(a, b int) bool { return a == b }) {
		t.Error("CmpVec.EqualFunc mismatch")
	}
	if cv.Compare(CmpVecOf(1, 2, 3, 2, 5)) >= 0 || cv.Compare(CmpVecOf(1, 2, 3, 2, 4)) != 0 {
		t.Error("CmpVec.Compare mismatch")
	}
	if got := slices.Collect(cv.ToSeq()); !slices.Equal(got, []int{1, 2, 3, 2, 4}) {
		t.Errorf("CmpVec.ToSeq = %v", got)
	}
	pairs := 0
	for range cv.ToSeq2() {
		pairs++
	}
	if pairs != 5 {
		t.Errorf("CmpVec.ToSeq2 count = %d", pairs)
	}
	if got := cv.SwapRemove(0); !got.IsSome() || got.Get() != 1 || !cv.Equal(CmpVecOf(4, 2, 3, 2)) {
		t.Fatalf("CmpVec.SwapRemove = %v, cv=%v", got, cv)
	}
	if cv.SwapRemove(-1).IsSome() || cv.SwapRemove(cv.Len()).IsSome() {
		t.Error("CmpVec out of range SwapRemove should be None")
	}
	cv.DeleteFunc(func(x int) bool { return x == 2 })
	if !cv.Equal(CmpVecOf(4, 3)) {
		t.Errorf("CmpVec.DeleteFunc = %v", cv)
	}

	// Ordered-specific additions: SortDesc/IsSortedDesc, Unique, Remove/DeleteAll, MinOpt/MaxOpt/MinMax, ToVec/ToSet
	var emptyCV CmpVec[int]
	if emptyCV.MinOpt().IsSome() || emptyCV.MaxOpt().IsSome() || emptyCV.MinMax().IsSome() {
		t.Error("empty CmpVec MinOpt/MaxOpt/MinMax should be None")
	}
	emptyCV.Unique()
	if !emptyCV.Empty() {
		t.Error("empty Unique should stay empty")
	}

	ord := CmpVecOf(3, 1, 2, 1, 3, 4, 2)
	if !ord.ToSet().Equal(SetOf(1, 2, 3, 4)) {
		t.Errorf("ToSet = %v", ord.ToSet())
	}
	if !slices.Equal(ord.ToVec(), VecOf(3, 1, 2, 1, 3, 4, 2)) {
		t.Errorf("ToVec = %v", ord.ToVec())
	}
	if ord.MinOpt().Get() != 1 || ord.MaxOpt().Get() != 4 || ord.MinMax().Get() != T2_(1, 4) {
		t.Errorf("MinOpt/MaxOpt/MinMax = %v/%v/%v", ord.MinOpt(), ord.MaxOpt(), ord.MinMax())
	}
	if !ord.Remove(1) || !ord.Equal(CmpVecOf(3, 2, 1, 3, 4, 2)) || ord.Remove(99) {
		t.Errorf("Remove = %v", ord)
	}
	ord.DeleteAll(2)
	if !ord.Equal(CmpVecOf(3, 1, 3, 4)) {
		t.Errorf("DeleteAll = %v", ord)
	}
	ord.Unique()
	if !ord.Equal(CmpVecOf(3, 1, 4)) {
		t.Errorf("Unique = %v", ord)
	}
	if ord.IsSortedDesc() {
		t.Error("unsorted should not be IsSortedDesc")
	}
	ord.SortDesc()
	if !ord.IsSortedDesc() || !ord.Equal(CmpVecOf(4, 3, 1)) {
		t.Errorf("SortDesc = %v", ord)
	}
}
