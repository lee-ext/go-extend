package ext

// Map transforms elements into a new vector.
func Map[T, R any, TS Iterator[T]](ts TS, fn func(T) R) Vec[R] {
	rs := Vec_[R](ts.Len())
	ts.ForEach(func(t T) {
		rs.Append(fn(t))
	})
	return rs
}

// IntactTo copies elements into the container created by toFn.
func IntactTo[T any, TS Iterator[T], RS FromIterator[T, RS]](
	ts TS, toFn func(int) RS,
) RS {
	rs := toFn(ts.Len())
	ts.ForEach(func(t T) {
		rs = rs.AppendSelf(t)
	})
	return rs
}

// MapTo transforms elements into the container created by toFn.
func MapTo[T, R any, TS Iterator[T], RS FromIterator[R, RS]](
	ts TS, fn func(T) R, toFn func(int) RS,
) RS {
	rs := toFn(ts.Len())
	ts.ForEach(func(t T) {
		rs = rs.AppendSelf(fn(t))
	})
	return rs
}

// MapWhile transforms elements into a new vector until fn returns none.
func MapWhile[T, R any, TS Iterator[T]](
	ts TS, fn func(T) Opt[R],
) Vec[R] {
	rs := Vec_[R](filterLen(ts.Len()))
	ts.ForEachWhile(func(t T) bool {
		r, b := fn(t).D()
		if b {
			rs = rs.AppendSelf(r)
		}
		return b
	})
	return rs
}

// MapWhileTo transforms elements into the destination until fn returns none.
func MapWhileTo[T, R any, TS Iterator[T], RS FromIterator[R, RS]](
	ts TS, fn func(T) Opt[R], toFn func(int) RS,
) RS {
	rs := toFn(filterLen(ts.Len()))
	ts.ForEachWhile(func(t T) bool {
		r, b := fn(t).D()
		if b {
			rs = rs.AppendSelf(r)
		}
		return b
	})
	return rs
}

// Flatten collects nested iterators into a new vector; the outer source must support repeated
// traversal.
func Flatten[T any, TS Iterator[T], TG Iterator[TS]](tg TG) Vec[T] {
	rs := Vec_[T](Reduce(tg, 0,
		func(l int, r TS) int {
			return l + r.Len()
		}))
	tg.ForEach(func(ts TS) {
		ts.ForEach(rs.Append)
	})
	return rs
}

// FlattenTo collects nested iterators into the destination; the outer source must support
// repeated traversal.
func FlattenTo[T any, TS Iterator[T], TG Iterator[TS], FlatTS FromIterator[T, FlatTS]](
	tg TG, toFn func(int) FlatTS,
) FlatTS {
	rs := toFn(Reduce(tg, 0,
		func(l int, r TS) int {
			return l + r.Len()
		}))
	tg.ForEach(func(ts TS) {
		ts.ForEach(func(t T) {
			rs = rs.AppendSelf(t)
		})
	})
	return rs
}

// FlatMap maps elements to nested iterators and collects their elements into a new vector.
func FlatMap[T, R any, TS Iterator[T], RS Iterator[R]](ts TS, fn func(T) RS) Vec[R] {
	return Flatten[R](Map(ts, fn))
}

// FlatMapTo maps elements to nested iterators and collects their elements into the destination.
func FlatMapTo[T, R any, TS Iterator[T], RS Iterator[R], FlatRS FromIterator[R, FlatRS]](
	ts TS, fn func(T) RS, toFn func(int) FlatRS,
) FlatRS {
	return FlattenTo(Map(ts, fn), toFn)
}

// Filter collects elements matching fn into a new vector.
func Filter[T any, TS Iterator[T]](ts TS, fn func(T) bool) Vec[T] {
	rs := Vec_[T](filterLen(ts.Len()))
	ts.ForEach(func(t T) {
		if fn(t) {
			rs.Append(t)
		}
	})
	return rs
}

// FilterTo collects elements matching fn into the destination.
func FilterTo[T any, TS Iterator[T], RS FromIterator[T, RS]](
	ts TS, fn func(T) bool, toFn func(int) RS,
) RS {
	rs := toFn(filterLen(ts.Len()))
	ts.ForEach(func(t T) {
		if fn(t) {
			rs = rs.AppendSelf(t)
		}
	})
	return rs
}

// FilterMap transforms elements into a new vector, skipping none results.
func FilterMap[T, R any, TS Iterator[T]](ts TS, fn func(T) Opt[R]) Vec[R] {
	rs := Vec_[R](filterLen(ts.Len()))
	ts.ForEach(func(t T) {
		if r, b := fn(t).D(); b {
			rs.Append(r)
		}
	})
	return rs
}

// FilterMapTo transforms elements into the destination, skipping none results.
func FilterMapTo[T, R any, TS Iterator[T], RS FromIterator[R, RS]](
	ts TS, fn func(T) Opt[R], toFn func(int) RS,
) RS {
	rs := toFn(filterLen(ts.Len()))
	ts.ForEach(func(t T) {
		if r, b := fn(t).D(); b {
			rs = rs.AppendSelf(r)
		}
	})
	return rs
}

// Reduce folds elements into seed using fn.
func Reduce[T, R any, TS Iterator[T]](ts TS, seed R, fn func(R, T) R) R {
	ts.ForEach(func(t T) {
		seed = fn(seed, t)
	})
	return seed
}

// ToDict indexes elements by the keys returned by kFn.
func ToDict[K comparable, T any, TS Iterator[T]](ts TS, kFn func(T) K) Dict[K, T] {
	return MapTo(ts, func(t T) KV[K, T] {
		return KV_(kFn(t), t)
	}, Dict_[K, T])
}

// VToDict collects key-value pairs returned by kvFn into a dictionary.
func VToDict[K comparable, V, T any, TS Iterator[T]](ts TS, kvFn func(T) (K, V)) Dict[K, V] {
	return MapTo(ts, func(t T) KV[K, V] {
		return KV_(kvFn(t))
	}, Dict_[K, V])
}

// GroupBy groups elements by the keys returned by kFn.
func GroupBy[K comparable, T any, TS Iterator[T]](ts TS, kFn func(T) K) MDict[K, T] {
	dict := MDict_[K, T](4)
	ts.ForEach(func(t T) {
		dict.Store(kFn(t), t)
	})
	return dict
}

// VGroupBy groups mapped values by the keys returned by kvFn.
func VGroupBy[K comparable, V, T any, TS Iterator[T]](ts TS, kvFn func(T) (K, V)) MDict[K, V] {
	dict := MDict_[K, V](4)
	ts.ForEach(func(t T) {
		dict.Store(kvFn(t))
	})
	return dict
}

// Estimate the length
func filterLen(length int) int {
	switch {
	case length < 8:
		return length
	case length < 32:
		len2 := length / 2
		if len2*2 < length {
			len2 += 1
		}
		return len2
	default:
		len4 := length / 4
		if len4*4 < length {
			len4 += 1
		}
		return len4
	}
}
