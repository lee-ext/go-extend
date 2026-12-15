package test

import (
	"slices"
	"testing"

	. "github.com/lee-ext/go-extend/ext"
)

func TestChannelsAreSeparateFromCollections(t *testing.T) {
	c := Chan_[int](0)
	sender, receiver := c.Split()
	for _, channel := range []any{c, sender, receiver} {
		switch channel.(type) {
		case Iterator[int], interface{ Iter() Iter[int] }, FromIterator[int, Chan[int]], FromIterator[int, Sender[int]]:
			t.Errorf("%T implements a collection interface", channel)
		}
	}
}

func TestChanBasics(t *testing.T) {
	c := Chan_[int](2)
	if c.Len() != 0 || c.Cap() != 2 || !c.Empty() || c.Full() {
		t.Fatalf("new chan len=%d cap=%d", c.Len(), c.Cap())
	}
	c.Send(1)
	c.Send(2)
	if c.Len() != 2 || !c.Full() || c.Empty() {
		t.Fatalf("after send len=%d full=%v", c.Len(), c.Full())
	}
	if c.TrySend(3) {
		t.Error("TrySend on full chan should return false")
	}
	if v := c.Recv(); !v.IsSome() || v.Get() != 1 {
		t.Errorf("Recv = %v", v)
	}
	if v := c.TryRecv(); !v.IsReceived() || v.ToOpt().Get() != 2 {
		t.Errorf("TryRecv = %v", v)
	}
	if v := c.TryRecv(); !v.IsChanEmpty() || v.IsReceived() || v.IsDisconnected() {
		t.Errorf("TryRecv on drained chan = %v", v)
	}
	c.Close()
	if v := c.TryRecv(); !v.IsDisconnected() || v.IsReceived() || v.IsChanEmpty() {
		t.Errorf("TryRecv on closed chan = %v", v)
	}
	if v := c.Recv(); v.IsSome() {
		t.Errorf("Recv on closed chan = %v", v)
	}
}

func TestChanSplit(t *testing.T) {
	c := Chan_[string](1)
	sx, rx := c.Split()
	sx.Send("hi")
	if v := rx.Recv(); !v.IsSome() || v.Get() != "hi" {
		t.Errorf("split recv = %v", v)
	}
	if !sx.TrySend("x") {
		t.Error("sender TrySend should succeed")
	}
	if sx.Len() != 1 || sx.Cap() != 1 || !sx.Full() || sx.Empty() {
		t.Errorf("sender meta len=%d cap=%d", sx.Len(), sx.Cap())
	}
	if sx.TrySend("y") {
		t.Error("sender TrySend on full chan should fail")
	}
	// drain the buffered "x" before closing, otherwise it stays readable
	if v := rx.Recv(); !v.IsSome() || v.Get() != "x" {
		t.Errorf("drain = %v", v)
	}
	sx.Close()
	if v := rx.TryRecv(); v.IsReceived() || !v.IsDisconnected() {
		t.Errorf("closed recv state = %v", v)
	}
	if rx.Len() != 0 || rx.Cap() != 1 || !rx.Empty() || rx.Full() {
		t.Errorf("receiver meta len=%d cap=%d", rx.Len(), rx.Cap())
	}
	if got := rx.Recv(); got.IsSome() {
		t.Errorf("closed Recv = %v", got)
	}
}

func TestChanRange(t *testing.T) {
	c := Chan_[int](3)
	sender, receiver := c.Split()
	for _, value := range []int{1, 2, 3} {
		sender.Send(value)
	}
	sender.Close()
	for value := range c {
		if value != 1 {
			t.Fatalf("first value = %d, want 1", value)
		}
		break
	}
	var rest []int
	for value := range receiver {
		rest = append(rest, value)
	}
	if !slices.Equal(rest, []int{2, 3}) {
		t.Errorf("remaining values = %v, want [2 3]", rest)
	}
}

func TestChanRecvResStates(t *testing.T) {
	c := Chan_[int](1)
	_, rx := c.Split()
	if r := rx.TryRecv(); !r.IsChanEmpty() || r.IsReceived() || r.IsDisconnected() {
		t.Errorf("empty state = %v", r)
	}
	if r := rx.TryRecv(); r.ToOpt().IsSome() {
		t.Errorf("empty ToOpt = %v", r.ToOpt())
	}
	c.Send(5)
	r := rx.TryRecv()
	if !r.IsReceived() || r.ToOpt().Get() != 5 {
		t.Errorf("received state = %v", r)
	}
	c.Close()
	r2 := rx.TryRecv()
	if !r2.IsDisconnected() || r2.IsReceived() || r2.IsChanEmpty() {
		t.Errorf("disconnected state = %v", r2)
	}
	if r2.ToOpt().IsSome() {
		t.Errorf("disconnected ToOpt = %v", r2.ToOpt())
	}
}

func TestChanConcurrency(t *testing.T) {
	c := Chan_[int](0)
	done := Promise_[int]()
	go func() {
		sum := 0
		for value := range c {
			sum += value
		}
		done.Complete(sum)
	}()
	for i := 1; i <= 5; i++ {
		c.Send(i)
	}
	c.Close()
	if v := done.Await(); v != 15 {
		t.Errorf("concurrent sum = %d", v)
	}
}
