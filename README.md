# go-extend

Generic collections, lazy callback iterators, optional values, results, tuples, concurrency helpers, and binary data utilities for Go.

## Getting Started

### Prerequisites

`go-extend` (`main` branch) requires [Go](https://go.dev/) **1.27** or above (generic methods with additional type parameters and `encoding/json/v2`).
For Go 1.23 compatibility, use the `old` branch.

### Installation

```sh
go get -u github.com/lee-ext/go-extend/ext
```

```go
import "github.com/lee-ext/go-extend/ext"
```

---

## Examples

### 1. Collections

#### `Vec`, `CmpVec`, and Views (`RevVec`, `IdxVec`, `VecM2`)

```go
package main

import (
	"fmt"

	"github.com/lee-ext/go-extend/ext"
)

func main() {
	// Vec: generic slice-backed vector
	v := ext.VecOf(3, 1, 2)
	v.Append(4)
	v.Appends(5, 6)
	fmt.Println(v.First(), v.Last(), v.Get(10)) // some(3) some(6) none
	fmt.Println(v.Pop())                        // some(6)

	// CmpVec: ordered vector with built-in sort, search, min/max, compact
	cv := ext.CmpVecOf(3, 1, 2, 2, 5)
	cv.Sort()
	cv.Compact()
	idx, found := cv.BinarySearch(3)
	fmt.Println(cv, idx, found, cv.Min(), cv.Max()) // [1 2 3 5] 2 true 1 5

	// Reverse and indexed views share backing storage
	rev := cv.ToReverse()
	fmt.Println(rev.First(), rev.ToVec()) // some(5) [5 3 2 1]

	// Zip two vectors together with VecM2
	names := ext.VecOf("alice", "bob")
	scores := ext.VecOf(95, 88, 70)
	zipped := ext.VecM2_(names, scores).ToVec()
	fmt.Println(zipped) // [(alice,95) (bob,88)]
}
```

#### `OptVec` (Optional-Element Vector)

```go
ov := ext.OptVecFrom([]int{10, 0, 30}, []bool{true, false, true})
ov.SetSome(1, 20)
ov.SetNone(0)
fmt.Println(ov.Len(), ov.Count(), ov.Get(1)) // 3 2 some(20)

data, _ := json.Marshal(ov)
fmt.Println(string(data)) // [null,20,30]
```

#### `Deque` (Ring Buffer)

```go
d := ext.DequeOf(2, 3)
d.PushFront(1)
d.PushBack(4)
fmt.Println(d.Front(), d.Back(), d.Get(2), d.Get(99)) // some(1) some(4) some(3) none

// Standard Go range-over-func support
for i, v := range d.ToSeq2() {
	fmt.Printf("%d:%d ", i, v) // 0:1 1:2 2:3 3:4
}
fmt.Println()

fmt.Println(d.PopFront(), d.PopBack()) // some(1) some(4)
d.Clear()
```

#### `Dict`, `MDict`, and `Set`

```go
// Dict
dict := ext.DictOf(ext.KV_("a", 1), ext.KV_("b", 2))
prev := dict.LoadOrStore("b", 20)
removed := dict.LoadAndDelete("a")
fmt.Println(prev, removed, dict.Len()) // some(2) some(1) 1

// MDict (multi-value map)
md := ext.MDict_[string, int](4)
md.Store("odd", 1)
md.MStore("odd", 3, 5)
fmt.Println(md.Load("odd")) // some([1 3 5])

// Set and set algebra
s1 := ext.SetOf(1, 2, 3)
s2 := ext.SetOf(3, 4)
fmt.Println(s1.Or(s2).Len())        // 4 (union: {1, 2, 3, 4})
fmt.Println(s1.And(s2).Len())       // 1 (intersection: {3})
fmt.Println(s1.Sub(s2).Len())       // 2 (difference: {1, 2})
fmt.Println(s1.Xor(s2).Len())       // 3 (symmetric difference: {1, 2, 4})
fmt.Println(s1.IsDisjoint(s2))      // false
fmt.Println(ext.SetOf(1, 2).IsSubset(s1)) // true
```

---

### 2. Lazy Iterators & Eager Functional Helpers

#### Lazy `Iter` Pipeline

```go
nums := ext.VecOf(1, 2, 3, 4, 5, 6)

// Nothing executes until a terminal operation (Collect, Reduce, ForEach, ForEachWhile) runs
squares := nums.Iter().
	Filter(func(n int) bool { return n%2 == 0 }).
	Map(func(n int) int { return n * n }).
	Collect(ext.Vec_[int])
fmt.Println(squares) // [4 16 36]

// FlatMap + FilterMap + Reduce
sum := ext.VecOf(1, 2, 3).Iter().
	FlatMap(func(n int) ext.Vec[int] { return ext.VecOf(n, n*10) }).
	FilterMap(func(n int) ext.Opt[int] { return ext.Opt_(n, n >= 10) }).
	Reduce(0, func(acc, n int) int { return acc + n })
fmt.Println(sum) // 60

// Short-circuiting traversal with ForEachWhile (returns true if completed, false if stopped early)
completed := nums.Iter().ForEachWhile(func(n int) bool {
	return n < 3
})
fmt.Println(completed) // false
```

#### Lazy Generators (`Gen` & `Range`)

```go
// Range creates half-open numeric generators: [0, end), [start, end), or with custom step
fmt.Println(ext.Range(5).ToVec())          // [0 1 2 3 4]
fmt.Println(ext.Range(2, 6).ToVec())       // [2 3 4 5]
fmt.Println(ext.Range(0, 10, 2).ToVec())   // [0 2 4 6 8]
fmt.Println(ext.Range(10, 0, -3).ToVec())  // [10 7 4 1]

// Gen_ creates an index-driven generator returning the same Gen[E] type
squares := ext.Gen_(func(i int) int { return i * i }, 5)
fmt.Println(squares.First(), squares.Last(), squares.Get(3)) // some(0) some(16) some(9)

// Lazy slicing, reversing, Iter pipeline, and standard Go range-over-func
sliced := ext.Range(1, 6).Skip(1).Take(3).Reverse().ToVec()
fmt.Println(sliced) // [4 3 2]

evenSquares := squares.Iter().
	Filter(func(n int) bool { return n%2 == 0 }).
	Collect(ext.Vec_[int])
fmt.Println(evenSquares) // [0 4 16]

for v := range ext.Range(3).ToSeq() {
	fmt.Printf("%d ", v) // 0 1 2
}
fmt.Println()
```

#### Eager Package Helpers (`func.go`)

```go
type User struct {
	ID   int
	Role string
	Name string
}

users := ext.VecOf(
	User{1, "admin", "Alice"},
	User{2, "user", "Bob"},
	User{3, "admin", "Carol"},
)

byID := ext.ToDict(users, func(u User) int { return u.ID })
namesByRole := ext.VGroupBy(users, func(u User) (string, string) { return u.Role, u.Name })
fmt.Println(byID.Load(1).Get().Name) // Alice
fmt.Println(namesByRole.Load("admin")) // some([Alice Carol])
```

---

### 3. Optional Values, Results, Tuples & Try

#### `Opt`, `NzOpt`, and Compact Numeric Options (`OptU`, `OptI`, `OptF`)

```go
// Opt[T] with JSON v2 support (including omitzero and StringifyNumbers)
type Config struct {
	Timeout ext.Opt[int]      `json:"timeout,omitzero"`
	Retries ext.OptU[uint8]   `json:"retries,omitzero"`
	Ratio   ext.OptF[float64] `json:"ratio,omitzero"`
	Tag     ext.NzOpt[string] `json:"tag,omitzero"`
}

cfg := Config{
	Timeout: ext.None[int](),
	Retries: ext.OptU_[uint8](3, true),
	Ratio:   ext.OptF_[float64](0, true), // present 0.0 is NOT omitted by omitzero
	Tag:     ext.NzOpt_("prod"),
}
b, _ := json.Marshal(cfg)
fmt.Println(string(b)) // {"retries":3,"ratio":0,"tag":"prod"}

// Use OptF.Equal instead of == because present 0.0 is encoded as -0.0
zero := ext.OptF_[float64](0, true)
var none ext.OptF[float64]
fmt.Println(zero.Equal(none)) // false
```

#### `Res`, `Try`, and `Tuple`

```go
// Result chaining
parse := func(s string) ext.Res[int] {
	return ext.Res_(strconv.Atoi(s))
}

r := parse("21").Map(func(n int) ext.Res[int] {
	return ext.ResOk(n * 2)
})
fmt.Println(r, r.GetOr(0)) // ok(42) 42

// Convert panics from Try helpers into Res[T]
safe := ext.ResTry(func() int {
	a := ext.Try1(strconv.Atoi("10"))
	b := ext.Try1(strconv.Atoi("bad"))
	return a + b
})
fmt.Println(safe.IsErr(), safe.GetOr(-1)) // true -1

// Tuples (T2..T9)
pair := ext.T2_("go", 1.27)
lang, ver := pair.D()
fmt.Println(pair, lang, ver) // (go,1.27) go 1.27
```

---

### 4. Concurrency

#### `Chan`, `Sender`, and `Receiver`

```go
ch := ext.Chan_[int](2)
tx, rx := ch.Split()

tx.Send(1)
tx.TrySend(2)
tx.Close()

if res := rx.TryRecv(); res.IsReceived() {
	fmt.Println(res.ToOpt().Get()) // 1
}
for v := range rx {
	fmt.Println(v) // 2
}
fmt.Println(rx.TryRecv().IsDisconnected()) // true
```

#### `Promise`

```go
p := ext.Promise_[string]()
timer := p.CompleteAfter(100*time.Millisecond, func() string {
	return "timeout"
})
defer timer.Stop()

go func() {
	p.Complete("done")
}()

fmt.Println(p.Await()) // done
```

#### `Actor`

```go
actor := ext.Actor_(16, ext.DeferFn_)
defer actor.Close()

count := 0
actor.Launch(func() { count += 10 })
res := actor.Await(func() int {
	count += 5
	return count
})
fmt.Println(res.Await()) // 15
```

#### `Launch`, `LaunchSturdy`, and Typed `Pool`

```go
// Safe goroutine with panic recovery
ext.Launch(func() {
	panic("recovered safely")
}, ext.DeferFn_)

// Auto-restarting worker (100ms minimum delay; coordinate cancellation inside fn)
// ext.LaunchSturdy(workerFn, ext.DeferFn_, 200*time.Millisecond)

// Typed sync.Pool (do not copy after first use)
pool := ext.Pool_(func() *bytes.Buffer {
	return new(bytes.Buffer)
})
buf := pool.Get()
buf.WriteString("hello")
buf.Reset()
pool.Put(buf)
```

---

### 5. Binary Data & BitMaps

#### `Bytes` and Numeric Conversions

```go
// Endian-aware mutable byte buffer (big-endian by default, *Le for little-endian)
buf := ext.Bytes_(16)
buf.WriteInt32(0, 0x01020304)
buf.WriteFloat64Le(4, 3.5)
buf.WriteString(12, "ext!")
fmt.Printf("%#x %v %s\n", buf.ReadInt32(0), buf.ReadFloat64Le(4), buf.ReadString(12, 4, true))
// 0x1020304 3.5 ext!

// Scalar numeric byte encoding (big-endian default, *Le for little-endian)
be := ext.NumberToBytes(uint16(0x0102))   // [0x01 0x02]
le := ext.NumberToBytesLe(uint16(0x0102)) // [0x02 0x01]
fmt.Println(ext.BytesToNumber[uint16](be), ext.BytesToNumberLe[uint16](le)) // 258 258

// Bulk native-endian copy
nums := ext.VecOf[uint32](10, 20, 30)
raw := ext.NumbersToBytes(nums)
back := ext.BytesToNumbers[uint32](raw)
fmt.Println(back) // [10 20 30]
```

#### `BitMap`, `BytesBitMap`, and `Bytes2BitMap`

```go
// Fixed-width integer bitmap
bm := ext.BitMap_[uint64](0)
bm.Set(1, true)
bm.Set(63, true)
fmt.Println(bm.Get(1), bm.Get(2), bm.Count()) // true false 2

// Growable byte-slice bitmap
bbm := ext.BytesBitMap_(nil)
bbm.Set(0, true)
bbm.Set(100, true)
fmt.Println(bbm.Get(100), bbm.Count(), bbm.Len()) // true 2 104

// Two-bit-per-slot bitmap (values 0..3)
b2 := ext.Bytes2BitMap_(nil)
b2.Set(0, 3)
b2.Set(5, 2)
fmt.Println(b2.Get(0), b2.Get(5)) // 3 2
```

---

## License

This project is licensed under the [MIT License](LICENSE).
