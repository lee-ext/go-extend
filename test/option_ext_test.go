package test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestOptSomeNone(t *testing.T) {
	some, none := Some(7), None[int]()
	if !some.IsSome() || some.IsNone() || none.IsSome() || !none.IsNone() {
		t.Fatal("bad IsSome/IsNone")
	}
	if v, b := some.D(); v != 7 || !b {
		t.Errorf("Some.D = %v,%v", v, b)
	}
	if v, b := none.D(); v != 0 || b {
		t.Errorf("None.D = %v,%v", v, b)
	}
	if none.Get_() != 0 || none.GetOr(5) != 5 || none.GetElse(func() int { return 6 }) != 6 {
		t.Error("bad None getters")
	}
	if some.Get_() != 7 || some.GetOr(5) != 7 || some.GetElse(func() int { return 6 }) != 7 {
		t.Error("bad Some getters")
	}
	if !slices.Equal(some.ToVec(), VecOf(7)) || none.ToVec().Len() != 0 {
		t.Error("bad ToVec")
	}
	if some.String() != "some(7)" || none.String() != "none" {
		t.Errorf("String = %q / %q", some.String(), none.String())
	}
	if !panics(func() { none.Get() }) {
		t.Error("None.Get should panic")
	}
	if Opt_(3, true).Get() != 3 || Opt_(3, false).IsSome() {
		t.Error("bad Opt_")
	}
	if Opt_(3, false) != None[int]() {
		t.Error("Opt_(3, false) must equal None[int]()")
	}
	if v, ok := Opt_(3, false).D(); v != 0 || ok {
		t.Errorf("Opt_(3, false).D() = %v, %v, want 0, false", v, ok)
	}
}

func TestOptJSON(t *testing.T) {
	if b, err := json.Marshal(Some(42)); err != nil || string(b) != "42" {
		t.Errorf("Marshal(Some) = %s, %v", b, err)
	}
	if b, err := json.Marshal(None[int]()); err != nil || string(b) != "null" {
		t.Errorf("Marshal(None) = %s, %v", b, err)
	}
	if b, err := json.Marshal(Some(42), json.StringifyNumbers(true)); err != nil || string(b) != `"42"` {
		t.Errorf("Marshal(Some, StringifyNumbers) = %s, %v", b, err)
	}
	var got Opt[int]
	if err := json.Unmarshal([]byte(`"99"`), &got, json.StringifyNumbers(true)); err != nil || !got.IsSome() || got.Get() != 99 {
		t.Errorf("Unmarshal(StringifyNumbers) = %v, %v", got, err)
	}
	if err := json.Unmarshal([]byte(`null`), &got); err != nil || !got.IsNone() {
		t.Errorf("Unmarshal(null) = %v, %v", got, err)
	}
	if err := (*Opt[int])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`1`))); err == nil {
		t.Error("nil Opt UnmarshalJSONFrom should error")
	}

	type payload struct {
		A Opt[int] `json:"a,omitzero"`
		B Opt[int] `json:"b,omitzero"`
	}
	b, err := json.Marshal(payload{A: None[int](), B: Some(0)})
	if err != nil || string(b) != `{"b":0}` {
		t.Errorf("Opt omitzero = %s, %v", b, err)
	}
}

func TestOptTake(t *testing.T) {
	o := Some(1)
	if got := o.Take(); got.Get() != 1 {
		t.Errorf("Take = %v", got)
	}
	if o.IsSome() {
		t.Error("Take should leave None")
	}
	if o.Take().IsSome() {
		t.Error("second Take should be None")
	}
}

func TestPtrToOpt(t *testing.T) {
	v := 9
	if got := PtrToOpt(&v); !got.IsSome() || got.Get() != 9 {
		t.Errorf("PtrToOpt(&v) = %v", got)
	}
	if got := PtrToOpt[int](nil); got.IsSome() {
		t.Errorf("PtrToOpt(nil) = %v", got)
	}
	p := Some(9).ToPtr()
	if p == nil || *p != 9 {
		t.Fatalf("Some.ToPtr = %v", p)
	}
	if None[int]().ToPtr() != nil {
		t.Error("None.ToPtr should be nil")
	}
}

func TestOptCombinatorsAndClear(t *testing.T) {
	o := Some(10)
	o.Clear()
	if !o.IsNone() || o.Get_() != 0 {
		t.Fatalf("Clear = %v", o)
	}

	if got := Some(4).Filter(func(x int) bool { return x%2 == 0 }); !got.IsSome() || got.Get() != 4 {
		t.Errorf("Filter match = %v", got)
	}
	if got := Some(3).Filter(func(x int) bool { return x%2 == 0 }); got.IsSome() {
		t.Errorf("Filter mismatch = %v", got)
	}
	if got := None[int]().Filter(func(int) bool { return true }); got.IsSome() {
		t.Errorf("None.Filter = %v", got)
	}

	if got := Some(1).Or(Some(2)); got.Get() != 1 {
		t.Errorf("Some.Or = %v", got)
	}
	if got := None[int]().Or(Some(2)); got.Get() != 2 {
		t.Errorf("None.Or = %v", got)
	}
	orCalls := 0
	if got := Some(1).OrElse(func() Opt[int] { orCalls++; return Some(2) }); got.Get() != 1 || orCalls != 0 {
		t.Errorf("Some.OrElse = %v, calls=%d", got, orCalls)
	}
	if got := None[int]().OrElse(func() Opt[int] { orCalls++; return Some(2) }); got.Get() != 2 || orCalls != 1 {
		t.Errorf("None.OrElse = %v, calls=%d", got, orCalls)
	}

	hits := 0
	Some(5).Call(func(x int) { hits += x }).NoneCall(func() { hits += 100 })
	if hits != 5 {
		t.Errorf("Some Call/NoneCall hits = %d", hits)
	}
	None[int]().Call(func(int) { hits += 10 }).NoneCall(func() { hits += 100 })
	if hits != 105 {
		t.Errorf("None Call/NoneCall hits = %d", hits)
	}

	if got := Some(42).Map(strconv.Itoa); !got.IsSome() || got.Get() != "42" {
		t.Errorf("Some.Map = %v", got)
	}
	if got := None[int]().Map(strconv.Itoa); got.IsSome() {
		t.Errorf("None.Map = %v", got)
	}
	if got := Some("42").FlatMap(func(s string) Opt[int] {
		n, err := strconv.Atoi(s)
		return Opt_(n, err == nil)
	}); !got.IsSome() || got.Get() != 42 {
		t.Errorf("Some.FlatMap = %v", got)
	}
	if got := None[string]().FlatMap(func(string) Opt[int] { return Some(1) }); got.IsSome() {
		t.Errorf("None.FlatMap = %v", got)
	}

	sentinel := errors.New("missing")
	if r := Some(7).ToRes(sentinel); !r.IsOk() || r.Get() != 7 {
		t.Errorf("Some.ToRes = %v", r)
	}
	if r := None[int]().ToRes(sentinel); !errors.Is(r.Err(), sentinel) {
		t.Errorf("None.ToRes = %v", r)
	}
	errCalls := 0
	if r := Some(7).ToResElse(func() error { errCalls++; return sentinel }); !r.IsOk() || errCalls != 0 {
		t.Errorf("Some.ToResElse = %v, calls=%d", r, errCalls)
	}
	if r := None[int]().ToResElse(func() error { errCalls++; return sentinel }); !errors.Is(r.Err(), sentinel) || errCalls != 1 {
		t.Errorf("None.ToResElse = %v, calls=%d", r, errCalls)
	}
}

func TestNzOpt(t *testing.T) {
	some := NzOpt_(3)
	if !some.IsSome() || some.IsNone() || some.Get() != 3 {
		t.Fatalf("NzOpt some = %v", some)
	}
	if v, b := some.D(); v != 3 || !b {
		t.Errorf("NzOpt.D = %v,%v", v, b)
	}
	none := NzOpt_(0)
	if none.IsSome() || !none.IsNone() {
		t.Fatalf("NzOpt none = %v", none)
	}
	if none.GetOr(4) != 4 || none.GetElse(func() int { return 5 }) != 5 {
		t.Error("bad NzOpt fallbacks")
	}
	if !none.ToOpt().IsNone() || none.ToOpt().IsSome() {
		t.Error("bad NzOpt.ToOpt none")
	}
	if got := some.ToOpt(); got.Get() != 3 {
		t.Errorf("NzOpt.ToOpt = %v", got)
	}
	if none.ToVec().Len() != 0 || some.ToVec().Get(0).Get() != 3 {
		t.Error("bad NzOpt.ToVec")
	}
	if some.String() != "some(3)" || none.String() != "none" {
		t.Errorf("NzOpt String = %q / %q", some.String(), none.String())
	}
	if !panics(func() { none.Get() }) {
		t.Error("NzOpt None.Get should panic")
	}
	if some.Get_() != 3 || none.Get_() != 0 {
		t.Errorf("NzOpt.Get_ = %d / %d", some.Get_(), none.Get_())
	}
	if taken := some.Take(); taken.Get() != 3 || !some.IsNone() {
		t.Errorf("NzOpt.Take = %v, rest=%v", taken, some)
	}
	some = NzOpt_(7)
	some.Clear()
	if !some.IsNone() || !some.IsZero() {
		t.Error("NzOpt.Clear should leave zero/none")
	}
	if negZero := NzOpt_(math.Copysign(0, -1)); !negZero.IsNone() || !negZero.IsZero() {
		t.Error("NzOpt(-0.0) should report IsNone and IsZero")
	}
	if b, err := json.Marshal(NzOpt_(42)); err != nil || string(b) != "42" {
		t.Errorf("NzOpt Marshal = %s, %v", b, err)
	}
	if b, err := json.Marshal(NzOpt_(0)); err != nil || string(b) != "null" {
		t.Errorf("NzOpt Marshal none = %s, %v", b, err)
	}
	if b, err := json.Marshal(NzOpt_(42), json.StringifyNumbers(true)); err != nil || string(b) != `"42"` {
		t.Errorf("NzOpt Marshal StringifyNumbers = %s, %v", b, err)
	}
	var nzGot NzOpt[int]
	if err := json.Unmarshal([]byte(`"19"`), &nzGot, json.StringifyNumbers(true)); err != nil || nzGot.Get() != 19 {
		t.Errorf("NzOpt Unmarshal StringifyNumbers = %v, %v", nzGot, err)
	}
	if err := json.Unmarshal([]byte(`null`), &nzGot); err != nil || !nzGot.IsNone() {
		t.Errorf("NzOpt Unmarshal null = %v, %v", nzGot, err)
	}
	if err := (*NzOpt[int])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`1`))); err == nil {
		t.Error("nil NzOpt UnmarshalJSONFrom should error")
	}
	type nzPayload struct {
		A NzOpt[float64] `json:"a,omitzero"`
		B NzOpt[float64] `json:"b,omitzero"`
	}
	if b, err := json.Marshal(nzPayload{A: NzOpt_(math.Copysign(0, -1)), B: NzOpt_(1.5)}); err != nil || string(b) != `{"b":1.5}` {
		t.Errorf("NzOpt omitzero = %s, %v", b, err)
	}
}

func TestOptU(t *testing.T) {
	o := OptU_[uint32](0, true)
	if !o.IsSome() || o.IsNone() || o.Get() != 0 {
		t.Fatalf("OptU some(0) = %v", o)
	}
	o.Set(42)
	if o.Get() != 42 || o.Get_() != 42 || o.GetOr(1) != 42 || o.GetElse(func() uint32 { return 2 }) != 42 {
		t.Errorf("OptU getters = %v", o)
	}
	n := OptU_[uint32](7, false)
	if n.IsSome() || !n.IsNone() || n.Get_() != 0 || n.GetOr(9) != 9 {
		t.Errorf("OptU none = %v", n)
	}
	if n.GetElse(func() uint32 { return 8 }) != 8 {
		t.Error("bad OptU GetElse")
	}
	if o.String() != "some(42)" || n.String() != "none" {
		t.Errorf("OptU String = %q / %q", o.String(), n.String())
	}
	if !panics(func() { n.Get() }) {
		t.Error("OptU none Get should panic")
	}
	b, err := json.Marshal(o)
	if err != nil || string(b) != "42" {
		t.Errorf("Marshal = %s, %v", b, err)
	}
	if b, _ := json.Marshal(n); string(b) != "null" {
		t.Errorf("Marshal none = %s", b)
	}
	var got OptU[uint32]
	if err := json.Unmarshal([]byte(`17`), &got); err != nil || got.Get() != 17 {
		t.Errorf("Unmarshal = %v, %v", got, err)
	}
	// UnmarshalJSON leaves the receiver untouched on "null".
	var nul OptU[uint32]
	nul.Set(1)
	if err := json.Unmarshal([]byte(`null`), &nul); err != nil || !nul.IsSome() {
		t.Errorf("Unmarshal null keeps prior state = %v, %v", nul, err)
	}
	var fresh OptU[uint32]
	if err := json.Unmarshal([]byte(`null`), &fresh); err != nil || fresh.IsSome() {
		t.Errorf("Unmarshal null on zero value = %v, %v", fresh, err)
	}
	if err := json.Unmarshal([]byte(`x`), &got); err == nil {
		t.Error("Unmarshal should fail on bad input")
	}
	if err := (*OptU[uint32])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`1`))); err == nil {
		t.Error("nil pointer Unmarshal should error")
	}
}

func TestOptUJSONUnsignedRange(t *testing.T) {
	var small OptU[uint8]
	if err := json.Unmarshal([]byte("200"), &small); err != nil || !small.IsSome() || small.Get() != 200 {
		t.Fatalf("Unmarshal(200) = %v, %v", small, err)
	}
	for _, invalid := range []string{"-2", "255", "256"} {
		if err := json.Unmarshal([]byte(invalid), &small); err == nil || !small.IsSome() || small.Get() != 200 {
			t.Errorf("Unmarshal(%s) must fail and preserve 200, got %v, %v", invalid, small, err)
		}
	}

	large := OptU_[uint64](math.MaxUint64-1, true)
	data, err := json.Marshal(large)
	if err != nil || string(data) != "18446744073709551614" {
		t.Fatalf("Marshal(%v) = %s, %v", large, data, err)
	}
	var decoded OptU[uint64]
	if err := json.Unmarshal(data, &decoded); err != nil || decoded != large {
		t.Fatalf("round trip = %v, %v, want %v", decoded, err, large)
	}
}

func TestCompactIntOptionsRejectReservedValues(t *testing.T) {
	u := OptU_[uint8](254, true)
	if !panics(func() { u.Set(math.MaxUint8) }) || !u.IsSome() || u.Get() != 254 {
		t.Fatalf("OptU.Set must reject the maximum and preserve 254, got %v", u)
	}
	if !panics(func() { OptU_[uint64](math.MaxUint64, true) }) || !OptU_[uint8](math.MaxUint8, false).IsNone() {
		t.Error("OptU_ must reject the maximum only when present")
	}

	i := OptI_[int8](-127, true)
	if !panics(func() { i.Set(math.MinInt8) }) || !i.IsSome() || i.Get() != -127 {
		t.Fatalf("OptI.Set must reject the minimum and preserve -127, got %v", i)
	}
	if !panics(func() { OptI_[int64](math.MinInt64, true) }) || !OptI_[int8](math.MinInt8, false).IsNone() {
		t.Error("OptI_ must reject the minimum only when present")
	}
	if err := json.Unmarshal([]byte("-128"), &i); err == nil || !i.IsSome() || i.Get() != -127 {
		t.Errorf("Unmarshal(-128) must fail and preserve -127, got %v, %v", i, err)
	}
}

func TestOptI(t *testing.T) {
	o := OptI_[int16](0, true)
	if !o.IsSome() || o.Get() != 0 {
		t.Fatalf("OptI some(0) = %v", o)
	}
	o.Set(-5)
	if o.Get() != -5 || o.Get_() != -5 || o.GetOr(1) != -5 || o.GetElse(func() int16 { return 2 }) != -5 {
		t.Errorf("OptI negative = %v", o)
	}
	o.Set(5)
	if o.Get() != 5 {
		t.Errorf("OptI positive = %v", o)
	}
	n := OptI_[int16](7, false)
	if n.IsSome() || !n.IsNone() || n.Get_() != 0 || n.GetOr(3) != 3 {
		t.Errorf("OptI none = %v", n)
	}
	if n.GetElse(func() int16 { return 4 }) != 4 || n.String() != "none" {
		t.Errorf("OptI none fallback = %v", n)
	}
	if o.String() != "some(5)" {
		t.Errorf("OptI String = %q", o.String())
	}
	if !panics(func() { n.Get() }) {
		t.Error("OptI none Get should panic")
	}
	if b, _ := json.Marshal(o); string(b) != "5" {
		t.Errorf("Marshal = %s", b)
	}
	if b, _ := json.Marshal(n); string(b) != "null" {
		t.Errorf("Marshal none = %s", b)
	}
	var got OptI[int16]
	if err := json.Unmarshal([]byte(`-12`), &got); err != nil || got.Get() != -12 {
		t.Errorf("Unmarshal = %v, %v", got, err)
	}
	var nul OptI[int16]
	nul.Set(1)
	if err := json.Unmarshal([]byte(`null`), &nul); err != nil || !nul.IsSome() {
		t.Errorf("Unmarshal null keeps prior state = %v, %v", nul, err)
	}
	var fresh OptI[int16]
	if err := json.Unmarshal([]byte(`null`), &fresh); err != nil || fresh.IsSome() {
		t.Errorf("Unmarshal null on zero value = %v, %v", fresh, err)
	}
	if err := json.Unmarshal([]byte(`zz`), &got); err == nil {
		t.Error("Unmarshal should fail on bad input")
	}
	if err := (*OptI[int16])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`1`))); err == nil {
		t.Error("nil pointer Unmarshal should error")
	}
}

func TestOptF(t *testing.T) {
	o := OptF_[float64](0, true)
	if !o.IsSome() || o.Get() != 0 {
		t.Fatalf("OptF some(0) = %v", o)
	}
	o.Set(2.5)
	if o.Get() != 2.5 || o.Get_() != 2.5 || o.GetOr(1) != 2.5 {
		t.Errorf("OptF getters = %v", o)
	}
	o.Set(-1.5)
	if o.Get() != -1.5 {
		t.Errorf("OptF negative = %v", o)
	}
	n := OptF_[float64](7, false)
	if n.IsSome() || !n.IsNone() || n.Get_() != 0 || n.GetOr(3.5) != 3.5 {
		t.Errorf("OptF none = %v", n)
	}
	if n.GetElse(func() float64 { return 4.5 }) != 4.5 || n.String() != "none" {
		t.Errorf("OptF none fallback = %v", n)
	}
	if o.String() != "some(-1.5)" {
		t.Errorf("OptF String = %q", o.String())
	}
	if !panics(func() { n.Get() }) {
		t.Error("OptF none Get should panic")
	}
	if got := o.ToOpt(); got.Get() != -1.5 || !got.IsSome() {
		t.Errorf("OptF.ToOpt = %v", got)
	}
	if got := n.ToOpt(); got.IsSome() {
		t.Errorf("OptF none ToOpt = %v", got)
	}
	f32 := OptF_[float32](1.25, true)
	if f32.Get() != 1.25 || !f32.IsSome() {
		t.Errorf("OptF float32 = %v", f32)
	}
	if zero32 := OptF_[float32](0, true); !zero32.IsSome() {
		t.Error("OptF float32 some(0) should be Some")
	}
	if b, _ := json.Marshal(o); string(b) != "-1.5" {
		t.Errorf("Marshal = %s", b)
	}
	if b, _ := json.Marshal(n); string(b) != "null" {
		t.Errorf("Marshal none = %s", b)
	}
	var got OptF[float64]
	if err := json.Unmarshal([]byte(`0.75`), &got); err != nil || got.Get() != 0.75 {
		t.Errorf("Unmarshal = %v, %v", got, err)
	}
	var nul OptF[float64]
	nul.Set(1)
	if err := json.Unmarshal([]byte(`null`), &nul); err != nil || !nul.IsSome() {
		t.Errorf("Unmarshal null keeps prior state = %v, %v", nul, err)
	}
	var fresh OptF[float64]
	if err := json.Unmarshal([]byte(`null`), &fresh); err != nil || fresh.IsSome() {
		t.Errorf("Unmarshal null on zero value = %v, %v", fresh, err)
	}
	if err := json.Unmarshal([]byte(`nope`), &got); err == nil {
		t.Error("Unmarshal should fail on bad input")
	}
	if err := (*OptF[float64])(nil).UnmarshalJSONFrom(jsontext.NewDecoder(strings.NewReader(`1`))); err == nil {
		t.Error("nil pointer Unmarshal should error")
	}
}

func TestCompactOptionsUseJSONSyntax(t *testing.T) {
	var uBad OptU[uint8]
	if err := json.Unmarshal([]byte("01"), &uBad); err == nil {
		t.Errorf("OptU accepted an invalid leading zero: %v", uBad)
	}
	u := OptU_[uint8](7, true)
	if err := json.Unmarshal([]byte(`"7"`), &u); err == nil || u.Get() != 7 {
		t.Errorf("OptU accepted string without StringifyNumbers: %v, %v", u, err)
	}
	i := OptI_[int8](-7, true)
	if err := json.Unmarshal([]byte("+1"), &i); err == nil || i.Get() != -7 {
		t.Errorf("OptI accepted an invalid plus sign: %v, %v", i, err)
	}
	var fBad OptF[float64]
	if err := json.Unmarshal([]byte("0x1p2"), &fBad); err == nil {
		t.Errorf("OptF accepted hex float: %v", fBad)
	}
	f := OptF_[float64](7, true)
	for _, input := range []string{"NaN", "+Inf", `"4"`} {
		if err := json.Unmarshal([]byte(input), &f); err == nil || f.Get() != 7 {
			t.Errorf("OptF.Unmarshal(%s) = %v, %v", input, f, err)
		}
	}
	if err := json.Unmarshal([]byte(" \nnull\t"), &f); err != nil || f.Get() != 7 {
		t.Errorf("OptF.Unmarshal(null) = %v, %v", f, err)
	}
	for _, value := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
		if data, err := json.Marshal(OptF_[float64](value, true)); err == nil {
			t.Errorf("OptF.Marshal(%v) returned %q without an error", value, data)
		}
	}

	// JSON v2 StringifyNumbers option propagation
	if data, err := json.Marshal(u, json.StringifyNumbers(true)); err != nil || string(data) != `"7"` {
		t.Errorf("OptU Marshal StringifyNumbers = %s, %v", data, err)
	}
	if err := json.Unmarshal([]byte(`"42"`), &u, json.StringifyNumbers(true)); err != nil || u.Get() != 42 {
		t.Errorf("OptU Unmarshal StringifyNumbers = %v, %v", u, err)
	}
	if data, err := json.Marshal(i, json.StringifyNumbers(true)); err != nil || string(data) != `"-7"` {
		t.Errorf("OptI Marshal StringifyNumbers = %s, %v", data, err)
	}
	if err := json.Unmarshal([]byte(`"-12"`), &i, json.StringifyNumbers(true)); err != nil || i.Get() != -12 {
		t.Errorf("OptI Unmarshal StringifyNumbers = %v, %v", i, err)
	}
	if data, err := json.Marshal(f, json.StringifyNumbers(true)); err != nil || string(data) != `"7"` {
		t.Errorf("OptF Marshal StringifyNumbers = %s, %v", data, err)
	}
	if err := json.Unmarshal([]byte(`"1.25"`), &f, json.StringifyNumbers(true)); err != nil || f.Get() != 1.25 {
		t.Errorf("OptF Unmarshal StringifyNumbers = %v, %v", f, err)
	}
}

func TestOptFZeroRoundTrip(t *testing.T) {
	t.Run("float32", testOptFZeroRoundTrip[float32])
	t.Run("float64", testOptFZeroRoundTrip[float64])
}

func testOptFZeroRoundTrip[T float32 | float64](t *testing.T) {
	zero := OptF_[T](0, true)
	if negativeZero := OptF_[T](T(math.Copysign(0, -1)), true); !negativeZero.IsNone() {
		t.Errorf("negative zero in constructor = %v, want none", negativeZero)
	}
	got := zero.GetElse(func() T { return 1 })
	if got != 0 || math.Signbit(float64(got)) {
		t.Errorf("GetElse = %v, want positive zero", got)
	}
	data, err := json.Marshal(zero)
	if err != nil || string(data) != "0" {
		t.Errorf("Marshal = %s, %v, want 0", data, err)
	}
	for _, encoded := range [][]byte{data, []byte("-0")} {
		var decoded OptF[T]
		if err := json.Unmarshal(encoded, &decoded); err != nil || !decoded.IsSome() || decoded.Get() != 0 || math.Signbit(float64(decoded.Get())) {
			t.Errorf("Unmarshal(%s) = %v, %v, want present positive zero", encoded, decoded, err)
		}
	}
}

func TestCompactOptSymmetryAndCustomTypes(t *testing.T) {
	type myU uint32
	type myI int32
	type myF float64

	u := OptU_[myU](10, true)
	if u.IsZero() {
		t.Fatal("OptU some must not be IsZero")
	}
	if v, ok := u.D(); !ok || v != 10 || u.ToOpt().Get() != 10 {
		t.Fatalf("OptU custom D/ToOpt = %v, %v", v, ok)
	}
	u.Clear()
	if !u.IsZero() {
		t.Fatal("OptU cleared must be IsZero")
	}
	if v, ok := u.D(); ok || v != 0 || u.ToOpt().IsSome() {
		t.Fatalf("OptU Clear = %v, %v", v, ok)
	}

	i := OptI_[myI](-5, true)
	if i.IsZero() {
		t.Fatal("OptI some must not be IsZero")
	}
	if v, ok := i.D(); !ok || v != -5 || i.ToOpt().Get() != -5 {
		t.Fatalf("OptI custom D/ToOpt = %v, %v", v, ok)
	}
	i.Clear()
	if !i.IsZero() {
		t.Fatal("OptI cleared must be IsZero")
	}
	if v, ok := i.D(); ok || v != 0 || i.ToOpt().IsSome() {
		t.Fatalf("OptI Clear = %v, %v", v, ok)
	}

	f := OptF_[myF](0, true)
	var fNone OptF[myF]
	if f.Equal(fNone) || fNone.Equal(f) || !f.Equal(OptF_[myF](0, true)) || !fNone.Equal(OptF[myF]{}) {
		t.Error("OptF.Equal failed to distinguish Some(0) and None")
	}
	if !f.IsSome() || f.IsZero() || !fNone.IsZero() {
		t.Error("OptF.IsZero failed")
	}
	if v, ok := f.D(); !ok || v != 0 || f.ToOpt().Get() != 0 {
		t.Fatalf("OptF custom D/ToOpt = %v, %v", v, ok)
	}
	f.Clear()
	if v, ok := f.D(); ok || v != 0 || f.ToOpt().IsSome() {
		t.Fatalf("OptF Clear = %v, %v", v, ok)
	}

	type floatPayload struct {
		A OptF[float64] `json:"a,omitzero"`
		B OptF[float64] `json:"b,omitzero"`
	}
	b, err := json.Marshal(floatPayload{A: OptF[float64]{}, B: OptF_[float64](0, true)})
	if err != nil || string(b) != `{"b":0}` {
		t.Errorf("OptF omitzero = %s, %v", b, err)
	}
}
