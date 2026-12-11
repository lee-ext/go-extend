package ext

import "testing"

func TestDequeClearsLastSlot(t *testing.T) {
	for _, tc := range []struct {
		name string
		pop  func(Deque[*int]) Opt[*int]
	}{
		{"front", Deque[*int].PopFront},
		{"back", Deque[*int].PopBack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := new(int)
			d := DequeOf(new(int), value)
			d.PopFront()
			slot := d.head

			if got := tc.pop(d); got.IsNone() || got.Get() != value || !d.Empty() {
				t.Fatalf("last pop = %v, deque length = %d", got, d.Len())
			}
			if d.data[:cap(d.data)][slot] != nil {
				t.Fatal("backing array still holds the popped pointer")
			}
		})
	}
}
