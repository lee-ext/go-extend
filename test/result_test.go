package test

import (
	"errors"
	"strings"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

var _ResErr = errors.New("boom")

func TestResRejectsErrorValues(t *testing.T) {
	var typedNil *strings.Reader // An ordinary pointer remains a valid success value.
	if !ResOk(typedNil).IsOk() {
		t.Fatal("nil pointer success should be ok")
	}
	var typedNilError *resultTestError
	for _, value := range []any{_ResErr, typedNilError} {
		constructors := []struct {
			name string
			call func()
		}{
			{"Res_ success", func() { Res_(value, nil) }},
			{"Res_ error", func() { Res_(value, _ResErr) }},
			{"ResOpt success", func() { ResOpt(value, true, nil) }},
			{"ResOpt none", func() { ResOpt(value, false, nil) }},
			{"ResOpt error", func() { ResOpt(value, true, _ResErr) }},
			{"ResOk", func() { ResOk(value) }},
		}
		for _, constructor := range constructors {
			func() {
				defer func() {
					r := recover()
					err, ok := r.(error)
					if !ok {
						t.Errorf("%s(%T) should panic with an error, got %T", constructor.name, value, r)
						return
					}
					if err.Error() != "result: value must not implement error" {
						t.Errorf("%s(%T) panic = %v", constructor.name, value, err)
					}
				}()
				constructor.call()
			}()
		}
	}
}

type resultTestError struct{}

func (*resultTestError) Error() string { return "test error" }

func TestResOk(t *testing.T) {
	r := ResOk(3)
	if !r.IsOk() || r.IsErr() || r.IsNone() {
		t.Fatalf("ResOk states = %v", r)
	}
	if r.Get() != 3 || r.Get_() != 3 || r.GetOr(9) != 3 || r.GetElse(func() int { return 8 }) != 3 {
		t.Errorf("ResOk getters = %v", r)
	}
	if v, err := r.D(); v != 3 || err != nil {
		t.Errorf("ResOk.D = %v,%v", v, err)
	}
	if err := r.Err(); err == nil || !strings.Contains(err.Error(), "ok") {
		t.Errorf("ResOk.Err = %v", err)
	}
	if o := r.ToOpt(); !o.IsSome() || o.Get() != 3 {
		t.Errorf("ResOk.ToOpt = %v", o)
	}
	if _, err := Res_(3, nil).D(); err != nil {
		t.Errorf("Res_ ok err = %v", err)
	}
}

func TestResErr(t *testing.T) {
	r := ResErr[int](_ResErr)
	if r.IsOk() || !r.IsErr() || r.IsNone() {
		t.Fatalf("ResErr states = %v", r)
	}
	if v, err := r.D(); v != 0 || !errors.Is(err, _ResErr) {
		t.Errorf("ResErr.D = %v,%v", v, err)
	}
	if err := r.Err(); !errors.Is(err, _ResErr) {
		t.Errorf("ResErr.Err = %v", err)
	}
	if r.Get_() != 0 || r.GetOr(7) != 7 || r.GetElse(func() int { return 6 }) != 6 {
		t.Error("bad ResErr fallbacks")
	}
	if o := r.ToOpt(); o.IsSome() {
		t.Errorf("ResErr.ToOpt = %v", o)
	}
	if !panics(func() { r.Get() }) {
		t.Error("ResErr.Get should panic")
	}
	if mapped := r.Map(func(i int) Res[string] { return ResOk("x") }); !errors.Is(mapped.Err(), _ResErr) {
		t.Errorf("ResErr.Map = %v", mapped)
	}
	if _, err := Res_(3, _ResErr).D(); !errors.Is(err, _ResErr) {
		t.Errorf("Res_ err = %v", err)
	}
	if def := ResErr[int](nil); def.IsOk() || def.IsNone() || !strings.Contains(def.Err().Error(), "unspecified error") {
		t.Errorf("ResErr(nil) should carry the unspecified error, got %v", def)
	}
}

func TestResNone(t *testing.T) {
	r := ResNone[int]()
	if r.IsOk() || !r.IsNone() || !r.IsErr() {
		t.Fatalf("ResNone states = %v", r)
	}
	if v, err := r.D(); v != 0 || err == nil {
		t.Errorf("ResNone.D = %v,%v", v, err)
	}
	if r.Get_() != 0 || r.GetOr(4) != 4 || r.ToOpt().IsSome() {
		t.Error("bad ResNone fallbacks")
	}
	if !panics(func() { r.Get() }) {
		t.Error("ResNone.Get should panic")
	}
}

func TestResUnitAndOpt(t *testing.T) {
	if u := ResUnit(nil); !u.IsOk() || u.Get() != (Unit{}) {
		t.Errorf("ResUnit ok = %v", u)
	}
	if u := ResUnit(_ResErr); !errors.Is(u.Err(), _ResErr) {
		t.Errorf("ResUnit err = %v", u)
	}
	if r := ResOpt(5, true, nil); r.Get() != 5 {
		t.Errorf("ResOpt some = %v", r)
	}
	if r := ResOpt(5, false, nil); !r.IsNone() {
		t.Errorf("ResOpt none = %v", r)
	}
	if r := ResOpt(5, true, _ResErr); !errors.Is(r.Err(), _ResErr) {
		t.Errorf("ResOpt err wins = %v", r)
	}
	if (Unit{}).String() != "unit" {
		t.Errorf("Unit.String = %q", (Unit{}).String())
	}
}

func TestResCall(t *testing.T) {
	hits := 0
	ResOk(1).Call(func(int) { hits++ }).ErrCall(func(error) { hits += 10 })
	if hits != 1 {
		t.Errorf("ok Call hits = %d", hits)
	}
	hits = 0
	ResErr[int](_ResErr).Call(func(int) { hits++ }).ErrCall(func(error) { hits += 10 })
	if hits != 10 {
		t.Errorf("err ErrCall hits = %d", hits)
	}
	hits = 0
	ResNone[int]().Call(func(int) { hits++ }).ErrCall(func(error) { hits += 10 })
	if hits != 10 {
		t.Errorf("none ErrCall hits = %d", hits)
	}
}

func TestResMap(t *testing.T) {
	got := ResOk(2).Map(func(i int) Res[string] { return ResOk(strings.Repeat("a", i)) })
	if v, err := got.D(); v != "aa" || err != nil {
		t.Errorf("Map = %v,%v", v, err)
	}
	chained := ResOk(1).
		Map(func(i int) Res[int] { return ResOk(i + 1) }).
		Map(func(i int) Res[int] { return ResErr[int](_ResErr) }).
		Map(func(i int) Res[int] { return ResOk(i + 100) })
	if !errors.Is(chained.Err(), _ResErr) {
		t.Errorf("chained Map = %v", chained)
	}
}

func TestResZeroValueIsOk(t *testing.T) {
	var zero Res[int]
	if !zero.IsOk() || zero.IsErr() || zero.IsNone() || zero.Get() != 0 {
		t.Fatalf("zero Res must be ok(0), got %v", zero)
	}
	if v, err := zero.D(); v != 0 || err != nil {
		t.Fatalf("zero Res.D = %v, %v", v, err)
	}
	if zero.String() != "ok(0)" {
		t.Errorf("zero Res.String = %q", zero.String())
	}
}

func TestResNonePropagation(t *testing.T) {
	for _, source := range []Res[int]{ResNone[int](), ResOpt(1, false, nil)} {
		mapped := source.Map(func(int) Res[string] {
			t.Fatal("Map must not call the callback for none")
			return ResOk("unexpected")
		})
		if !mapped.IsNone() {
			t.Fatal("Map should preserve none")
		}
		if !mapped.To[bool]().IsNone() {
			t.Fatal("To should preserve none after Map")
		}
		if !source.To[string]().IsNone() {
			t.Fatal("To should preserve none")
		}
	}
	converted := ResErr[int](_ResErr).To[string]()
	if converted.IsNone() || !errors.Is(converted.Err(), _ResErr) {
		t.Fatal("To should preserve the original error")
	}
	if !panics(func() { ResOk(1).To[string]() }) {
		t.Fatal("To on success should panic")
	}
}

func TestResTry(t *testing.T) {
	ok := ResTry(func() int { return 11 })
	if ok.Get() != 11 || !ok.IsOk() {
		t.Errorf("ResTry ok = %v", ok)
	}
	e := ResTry(func() int { panic(_ResErr) })
	if !errors.Is(e.Err(), _ResErr) {
		t.Errorf("ResTry error panic = %v", e)
	}
	s := ResTry(func() int { panic("raw") })
	if !strings.Contains(s.Err().Error(), "raw") {
		t.Errorf("ResTry raw panic = %v", s)
	}
	// Go 1.21+ turns panic(nil) into runtime.PanicNilError, so this is an Err.
	if ResTry(func() int { panic(nil) }).IsErr() != true {
		t.Error("ResTry panic(nil) should be err")
	}
}

func TestResAnyStates(t *testing.T) {
	cases := []struct {
		name   string
		result Res[any]
		value  any
		none   bool
	}{
		{"success", ResOk[any](42), 42, false},
		{"error", ResErr[any](_ResErr), nil, false},
		{"none", ResNone[any](), nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.result
			ok := tc.name == "success"
			if r.IsOk() != ok || r.IsErr() == ok || r.IsNone() != tc.none {
				t.Fatal("incorrect state")
			}
			value, err := r.D()
			if value != tc.value || (err == nil) != ok {
				t.Fatalf("D = %v, %v", value, err)
			}
			if tc.name == "error" && (err != _ResErr || r.Err() != _ResErr) {
				t.Fatal("original error must be preserved")
			}
			if r.ToOpt().IsSome() != ok || r.Get_() != tc.value {
				t.Fatal("incorrect optional or default value")
			}
			want := any("fallback")
			if ok {
				want = tc.value
			}
			fallbackCalls := 0
			if r.GetOr("fallback") != want || r.GetElse(func() any {
				fallbackCalls++
				return "fallback"
			}) != want {
				t.Fatal("incorrect fallback value")
			}
			if (fallbackCalls == 0) != ok {
				t.Fatal("incorrect fallback callback execution")
			}
			calls, errCalls := 0, 0
			r.Call(func(value any) {
				calls++
				if value != tc.value {
					t.Fatal("incorrect callback value")
				}
			}).ErrCall(func(callbackErr error) {
				errCalls++
				if callbackErr != err {
					t.Fatal("incorrect callback error")
				}
			})
			if (calls == 1) != ok || (errCalls == 0) != ok {
				t.Fatal("incorrect callback execution")
			}
			mapped := r.Map(func(value any) Res[any] { return ResOk(value) })
			if mapped.IsOk() != ok || mapped.IsNone() != tc.none {
				t.Fatal("Map changed state")
			}
			if !ok {
				converted := r.To[any]()
				if converted.IsNone() != tc.none || converted.Err() != err {
					t.Fatal("To changed failure state")
				}
			}
			func() {
				defer func() {
					recovered := recover()
					if ok && recovered != nil {
						t.Fatalf("unexpected panic: %v", recovered)
					}
					if !ok && recovered != err {
						t.Fatalf("Get panic = %v, want %v", recovered, err)
					}
				}()
				if r.Get() != tc.value {
					t.Fatal("incorrect Get value")
				}
			}()
		})
	}
}

func TestResErrorInterface(t *testing.T) {
	r := ResErr[error](_ResErr)
	if r.IsOk() || r.Get_() != nil || r.ToOpt().IsSome() {
		t.Fatal("error must not be treated as success for T=error")
	}
	if value, err := r.D(); value != nil || err != _ResErr {
		t.Fatalf("D = %v, %v", value, err)
	}
	var typedNil *resultTestError
	if r := ResErr[any](typedNil); r.IsOk() || r.IsNone() || r.Err() != typedNil {
		t.Fatal("typed nil error must remain failure")
	}
}

func TestResString(t *testing.T) {
	if got := ResOk(42).String(); got != "ok(42)" {
		t.Errorf("ResOk.String() = %q", got)
	}
	if got := ResErr[int](_ResErr).String(); got != "err(boom)" {
		t.Errorf("ResErr.String() = %q", got)
	}
	if got := ResNone[int]().String(); got != "none" {
		t.Errorf("ResNone.String() = %q", got)
	}
}

func TestResCombinatorsAndTryContract(t *testing.T) {
	if v := ResOk(5).ToVec(); len(v) != 1 || v[0] != 5 {
		t.Errorf("ResOk.ToVec = %v", v)
	}
	if len(ResErr[int](_ResErr).ToVec()) != 0 || len(ResNone[int]().ToVec()) != 0 {
		t.Error("non-ok ToVec should be empty")
	}

	// GetElseErr
	if got := ResOk(5).GetElseErr(func(error) int { return 0 }); got != 5 {
		t.Errorf("ResOk.GetElseErr = %d", got)
	}
	if got := ResErr[int](_ResErr).GetElseErr(func(err error) int {
		if errors.Is(err, _ResErr) {
			return 9
		}
		return 0
	}); got != 9 {
		t.Errorf("ResErr.GetElseErr = %d", got)
	}
	if got := ResNone[int]().GetElseErr(func(err error) int {
		if err != nil {
			return 7
		}
		return 0
	}); got != 7 {
		t.Errorf("ResNone.GetElseErr = %d", got)
	}

	// Or / OrElse
	if got := ResOk(1).Or(ResOk(2)); got.Get() != 1 {
		t.Errorf("ResOk.Or = %v", got)
	}
	if got := ResErr[int](_ResErr).Or(ResOk(2)); got.Get() != 2 {
		t.Errorf("ResErr.Or = %v", got)
	}
	if got := ResNone[int]().Or(ResOk(3)); got.Get() != 3 {
		t.Errorf("ResNone.Or = %v", got)
	}
	orCalls := 0
	if got := ResOk(1).OrElse(func(error) Res[int] { orCalls++; return ResOk(2) }); got.Get() != 1 || orCalls != 0 {
		t.Errorf("ResOk.OrElse = %v, calls=%d", got, orCalls)
	}
	if got := ResErr[int](_ResErr).OrElse(func(err error) Res[int] {
		orCalls++
		if errors.Is(err, _ResErr) {
			return ResOk(4)
		}
		return ResNone[int]()
	}); got.Get() != 4 || orCalls != 1 {
		t.Errorf("ResErr.OrElse = %v, calls=%d", got, orCalls)
	}
	if got := ResNone[int]().OrElse(func(err error) Res[int] {
		if err == nil {
			t.Error("ResNone.OrElse should pass sentinel error")
		}
		return ResOk(8)
	}); got.Get() != 8 {
		t.Errorf("ResNone.OrElse = %v", got)
	}

	// MapErr
	wrapped := errors.New("wrapped")
	if got := ResOk(5).MapErr(func(error) error { return wrapped }); !got.IsOk() || got.Get() != 5 {
		t.Errorf("ResOk.MapErr = %v", got)
	}
	if got := ResNone[int]().MapErr(func(error) error { return wrapped }); !got.IsNone() {
		t.Errorf("ResNone.MapErr = %v", got)
	}
	if got := ResErr[int](_ResErr).MapErr(func(err error) error { return wrapped }); !errors.Is(got.Err(), wrapped) {
		t.Errorf("ResErr.MapErr = %v", got)
	}
	if got := ResErr[int](_ResErr).MapErr(func(error) error { return nil }); !got.IsErr() || got.IsNone() {
		t.Errorf("ResErr.MapErr(nil) should remain non-none error, got %v", got)
	}

	// MapVal
	if got := ResOk(3).MapVal(func(x int) string { return strings.Repeat("x", x) }); !got.IsOk() || got.Get() != "xxx" {
		t.Errorf("ResOk.MapVal = %v", got)
	}
	if got := ResErr[int](_ResErr).MapVal(func(int) string { return "bad" }); !errors.Is(got.Err(), _ResErr) {
		t.Errorf("ResErr.MapVal = %v", got)
	}
	if got := ResNone[int]().MapVal(func(int) string { return "bad" }); !got.IsNone() {
		t.Errorf("ResNone.MapVal = %v", got)
	}

	// ResTry must still enforce the bad-value contract when fn returns an error value normally.
	if !panics(func() { ResTry(func() any { return _ResErr }) }) {
		t.Error("ResTry returning an error value should panic with bad-value error")
	}
}
