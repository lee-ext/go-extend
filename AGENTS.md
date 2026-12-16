# Project Guide

## Layout and Toolchain

- Module: `github.com/lee-ext/go-extend`. Public library code is in `ext/`.
- Tests use the external `test` package in `test/`.
- Use the Go version in `go.mod`. The `old` branch targets Go 1.23. Use package functions for operations that require additional type parameters.
- CI is defined in `.github/workflows/ci.yml` and runs on pushes and pull requests.

## API Map

- Collections: `vec.go`, `cmp_vec.go`, `opt_vec.go`, `deque.go`, `dict.go`, `m_dict.go`, `set.go`, and `vec_m.go`.
- Traversal: `types.go` defines callback interfaces, `iter.go` provides lazy pipelines, and `func.go` provides eager collection helpers.
- Values: `option.go`, `num_opt.go`, `result.go`, `tuple.go`, and `try.go`.
- Concurrency: `chan.go`, `promise.go`, `actor.go`, `launch.go`, and `type_pool.go`.
- Binary data: `bytes.go`, `cast.go`, `num_bytes.go`, and `bit_map.go`.

## Style

- Run `gofmt`; group standard-library imports separately from module imports.
- Use `encoding/json` with `MarshalJSON` and `UnmarshalJSON` hooks on this branch.
- Use concise English Go doc comments beginning with the declaration name. Explain state, ownership, side effects, and exceptional behavior where relevant.
- Keep existing public names, including constructors ending in `_`, `D` destructuring methods, and `Get_` zero-value accessors.
- Start underscore-prefixed private types, constants, and package variables with a capital letter, such as `_ResBadValueErr`. Use lower camel case for local helpers and variables.
- Use `E` for collection elements, `K`/`V` for map entries, `T`/`R` for source/result types, and `E0`, `E1`, etc. for positional element types.
- Prefer descriptive local names such as `length`, `capacity`, and `restartDelay` over trailing underscores used to avoid built-in names.
- Preserve behavior when cleaning up code. Reuse existing operations before adding helpers or abstractions.

## Contracts to Preserve

- `Res[T]` is `struct{ v T; err error }` and must not box `T`. A nil `err` means success, so the zero value is `ok(zero T)`. Keep `v` zero whenever `err` is non-nil. Success constructors reject values implementing `error`.
- Result none is represented by the `_ResIsNoneErr` sentinel in `err`. `IsErr` includes none. `Err` returns a non-nil sentinel even on success. `D` returns nil error on success. `ResMap`, `ResMapVal`, `MapErr`, and `ResTo` preserve none. `ResTo` panics on success.
- `Promise` copies share state. Concurrent completion attempts select one winner. Multiple waiters can read the published result. `CompleteAfter` claims completion before evaluating its callback; cancellation of the underlying task belongs to the caller.
- `Actor` executes tasks serially. A task panic can leave its result promise incomplete. Coordinate `Close` with senders.
- Collection mutation requires caller synchronization. `Pool` is safe for concurrent use and must not be copied after first use.
- `Iter.Len` is a hint and `Empty` can be conservative. `Flatten` requires a repeatable outer source. Inspect eager and lazy paths before changing traversal.
- Consume `Chan` and `Receiver` with `range` or receive operations. Send values with `Send`, `TrySend`, or a send expression.

## Memory and Binary Data

- Establish slice ownership before retaining or returning data. Document whether returned slices are views or independent shallow copies, including lifetime, mutation, and concurrency conditions.
- Use `slices.Clone` or `bytes.Clone` when independent storage is required. Preserve existing shared views unless the requested change alters ownership.
- `VecOf`, vector views, bitmap constructors, and `D` accessors can share storage. `Deque` copies share its internal state.
- Unsafe byte/string casts borrow storage. Never mutate a string-backed slice. Keep borrowed buffers stable and unreused while their views are in use; avoid new asynchronous or retained unsafe borrows.
- Scalar numeric byte conversions use explicit endianness. Bulk numeric conversions copy storage and use native endianness.
- Compact numeric options reserve encodings for none. Check boundary and zero behavior before modifying these representations.

## Validation

```sh
gofmt -w ext test
go vet ./...
go build ./...
go test -race ./... -timeout 2m
```

- Add focused regression coverage for behavior changes that existing tests would miss.
- Check `git diff --check` before finishing.
