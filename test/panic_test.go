package test

import (
	"strings"
	"testing"
	"time"

	. "github.com/lee-ext/go-extend/ext"
)

// TestPanicValuesAreErrors verifies that library-raised panics carry error values.
func TestPanicValuesAreErrors(t *testing.T) {
	actor := Actor_(1, nil)
	defer actor.Close()
	var zeroPromise Promise[int]
	var zeroOptVec OptVec[int]
	var bitMap BitMap[uint8]

	cases := []struct {
		name string
		fn   func()
		want string
	}{
		{"Actor.Launch(nil)", func() { actor.Launch(nil) }, "actor: nil task"},
		{"Actor.Await(nil)", func() { actor.Await[int](nil) }, "actor: nil task"},
		{"Promise.CompleteAfter uninitialized", func() { zeroPromise.CompleteAfter(time.Millisecond, func() int { return 1 }) }, "promise: uninitialized promise"},
		{"Promise.CompleteAfter nil fn", func() { Promise_[int]().CompleteAfter(time.Millisecond, nil) }, "promise: nil completion function"},
		{"UnsafeCast size", func() { UnsafeCast[uint64](uint32(1)) }, "UnsafeCast: source and destination sizes differ"},
		{"UnsafeCast alignment", func() { UnsafeCast[uint32]([4]byte{}) }, "UnsafeCast: destination alignment exceeds source alignment"},
		{"BytesToNumbers length", func() { BytesToNumbers[uint32]([]byte{1, 2, 3}) }, "bytes: length is not a multiple of the element size: 3"},
		{"Opt.Get none", func() { None[int]().Get() }, "option: value is none"},
		{"OptVec.Set out of range", func() { zeroOptVec.Set(0, Some(1)) }, "optvec: index out of range"},
		{"Deque.Set out of range", func() { Deque_[int](0).Set(0, 1) }, "deque: index out of range"},
		{"BitMap.Set negative", func() { bitMap.Set(-1, true) }, "bitmap: negative index"},
		{"Res.Get none", func() { ResNone[int]().Get() }, "result: value is none"},
		{"ResOk error value", func() { ResOk[any](_ResErr) }, "result: value must not implement error"},
		{"Gen_ nil fn", func() { Gen_[int](nil, 1) }, "gen: generator function must not be nil"},
		{"Range zero step", func() { Range(0, 1, 0) }, "gen: step must not be zero"},
	}
	for _, tc := range cases {
		r := panicValue(tc.fn)
		err, ok := r.(error)
		if !ok {
			t.Errorf("%s: panic value %#v (%T) is not an error", tc.name, r, r)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: panic error = %q, want %q", tc.name, err.Error(), tc.want)
		}
	}
}
