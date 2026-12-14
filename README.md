# go-extend

Generic collections, iterators, optional values, results, and concurrency helpers for Go.

## Install on Go 1.23

The `old` branch supports Go 1.23 and later. Pin the compatibility release because
`@latest` selects the newer release line, which requires a newer Go toolchain.

```sh
go get github.com/lee-ext/go-extend/ext@v0.6.10
```

```go
import "github.com/lee-ext/go-extend/ext"
```

## API differences from v0.7.4

Go 1.23 supports generic functions and types. Operations that need additional
type parameters take the receiver as their first argument.

| v0.7.4 | v0.6.10 |
| --- | --- |
| `it.Map(fn)` | `ext.IterMap(it, fn)` |
| `it.FilterMap(fn)` | `ext.IterFilterMap(it, fn)` |
| `it.FlatMap(fn)` | `ext.IterFlatMap(it, fn)` |
| `it.FlatMapEager(fn)` | `ext.IterFlatMapEager(it, fn)` |
| `it.Flatten[ext.Vec[int]]()` | `ext.IterFlatten(it)` |
| `it.Collect(ext.Vec_[int])` | `ext.IntactTo(it, ext.Vec_[int])` |
| `it.Reduce(seed, fn)` | `ext.Reduce(it, seed, fn)` |
| `result.Map(fn)` | `ext.ResMap(result, fn)` |
| `result.To[string]()` | `ext.ResTo[string](result)` |
| `actor.Await(fn)` | `ext.ActorAwait(actor, fn)` |

`Iter.Filter` and `Promise.Await` remain methods. `IterMap` evaluates its
callback during traversal, while `Map` immediately builds a vector.

```go
even := ext.VecOf(1, 2, 3, 4).Iter().Filter(func(n int) bool { return n%2 == 0 })
squares := ext.IterMap(even, func(n int) int { return n * n })
values := ext.IntactTo(squares, ext.Vec_[int]) // [4 16]
```

JSON uses Go 1.23's `encoding/json`. Options specific to JSON v2, including
`StringifyNumbers`, are unavailable.

When upgrading from v0.6.1, use `range` or receive operations to consume channels
and `Send`, `TrySend`, or a send expression to send values.
