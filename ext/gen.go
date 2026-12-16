package ext

import (
	"errors"
	"iter"
	"math"
)

var (
	_GenNilFuncErr       = errors.New("gen: generator function must not be nil")
	_GenStepZeroErr      = errors.New("gen: step must not be zero")
	_GenInvalidRangeErr  = errors.New("gen: range values must be finite")
	_GenCountOverflowErr = errors.New("gen: range length overflows int")
)

// Gen lazily generates a finite sequence of elements by zero-based index.
// Traversal is repeatable when the generator function is pure.
type Gen[E any] struct {
	fn    func(int) E
	count int
}

// Gen_ creates a generator that produces count elements using fn(index).
// Non-positive count returns an empty generator; positive count with a nil fn panics.
func Gen_[E any](fn func(int) E, count int) Gen[E] {
	if count <= 0 {
		return Gen[E]{}
	}
	if fn == nil {
		panic(_GenNilFuncErr)
	}
	return Gen[E]{fn: fn, count: count}
}

// Range creates a numeric generator from variadic arguments:
//   - 0 args: empty generator
//   - 1 arg (end): [0, end) with step 1
//   - 2 args (start, end): [start, end) with step 1
//   - 3+ args (start, end, step, ...): [start, end) for step > 0, or (end, start] for step < 0
//     (arguments beyond the third are ignored)
//
// It panics if step is zero, if floating-point range arguments are non-finite, or if the length
// overflows int.
func Range[E Number](args ...E) Gen[E] {
	switch len(args) {
	case 0:
		return Gen[E]{}
	case 1:
		return rangeWithStep(0, args[0], 1)
	case 2:
		return rangeWithStep(args[0], args[1], 1)
	default:
		return rangeWithStep(args[0], args[1], args[2])
	}
}

func rangeWithStep[E Number](start, end, step E) Gen[E] {
	if step == 0 {
		panic(_GenStepZeroErr)
	}
	// Detect floating-point types (including defined float types) without reflection.
	var half E = 1
	if half/2 != 0 {
		return floatRange(start, end, step)
	}
	return intRange(start, end, step)
}

func intRange[E Number](start, end, step E) Gen[E] {
	if step > 0 {
		if start >= end {
			return Gen[E]{}
		}
		diff := uint64(end) - uint64(start)
		stepU := uint64(step)
		countU := (diff-1)/stepU + 1
		if countU > uint64(math.MaxInt) {
			panic(_GenCountOverflowErr)
		}
		startU := uint64(start)
		return Gen[E]{
			fn: func(index int) E {
				return E(startU + uint64(index)*stepU)
			},
			count: int(countU),
		}
	}
	if start <= end {
		return Gen[E]{}
	}
	diff := uint64(start) - uint64(end)
	stepU := uint64(0) - uint64(step)
	countU := (diff-1)/stepU + 1
	if countU > uint64(math.MaxInt) {
		panic(_GenCountOverflowErr)
	}
	startU := uint64(start)
	return Gen[E]{
		fn: func(index int) E {
			return E(startU - uint64(index)*stepU)
		},
		count: int(countU),
	}
}

func floatRange[E Number](start, end, step E) Gen[E] {
	sf, ef, stepf := float64(start), float64(end), float64(step)
	if math.IsNaN(sf) || math.IsNaN(ef) || math.IsNaN(stepf) ||
		math.IsInf(sf, 0) || math.IsInf(ef, 0) || math.IsInf(stepf, 0) {
		panic(_GenInvalidRangeErr)
	}
	if (stepf > 0 && sf >= ef) || (stepf < 0 && sf <= ef) {
		return Gen[E]{}
	}
	raw := math.Ceil((ef - sf) / stepf)
	if math.IsInf(raw, 0) || raw > float64(math.MaxInt) {
		panic(_GenCountOverflowErr)
	}
	count := int(raw)
	for count > 0 {
		last := start + E(count-1)*step
		if (step > 0 && last < end) || (step < 0 && last > end) {
			break
		}
		count--
	}
	for count < math.MaxInt {
		next := start + E(count)*step
		if count > 0 && next == start+E(count-1)*step {
			break
		}
		if (step > 0 && next < end) || (step < 0 && next > end) {
			count++
		} else {
			break
		}
	}
	if count == 0 {
		return Gen[E]{}
	}
	return Gen[E]{
		fn: func(index int) E {
			return start + E(index)*step
		},
		count: count,
	}
}

// Iter returns a lazy iterator over the generator.
func (g Gen[E]) Iter() Iter[E] {
	return Iter[E]{ts: g}
}

// ForEach calls fn for each generated element.
func (g Gen[E]) ForEach(fn func(E)) {
	for i := range g.count {
		fn(g.fn(i))
	}
}

// ForEachWhile calls fn until it returns false or traversal ends, reporting whether traversal completed.
func (g Gen[E]) ForEachWhile(fn func(E) bool) bool {
	for i := range g.count {
		if !fn(g.fn(i)) {
			return false
		}
	}
	return true
}

// ToSeq returns a standard Go iterator over generated elements.
func (g Gen[E]) ToSeq() iter.Seq[E] {
	return func(yield func(E) bool) {
		g.ForEachWhile(yield)
	}
}

// ToSeq2 returns a standard Go iterator over zero-based index and generated element pairs.
func (g Gen[E]) ToSeq2() iter.Seq2[int, E] {
	return func(yield func(int, E) bool) {
		for i := range g.count {
			if !yield(i, g.fn(i)) {
				return
			}
		}
	}
}

// Len returns the number of elements that will be generated.
func (g Gen[E]) Len() int {
	return g.count
}

// Empty reports whether the generator yields no elements.
func (g Gen[E]) Empty() bool {
	return g.count == 0
}

// Get generates and returns the element at index, or none if out of range.
func (g Gen[E]) Get(index int) Opt[E] {
	if index >= 0 && index < g.count {
		return Some(g.fn(index))
	}
	return None[E]()
}

// First generates and returns the first element, or none if empty.
func (g Gen[E]) First() Opt[E] {
	return g.Get(0)
}

// Last generates and returns the last element, or none if empty.
func (g Gen[E]) Last() Opt[E] {
	return g.Get(g.count - 1)
}

// Reverse returns a lazy generator that yields elements in reverse order.
func (g Gen[E]) Reverse() Gen[E] {
	if g.count == 0 {
		return Gen[E]{}
	}
	count := g.count
	fn := g.fn
	return Gen[E]{
		fn: func(index int) E {
			return fn(count - 1 - index)
		},
		count: count,
	}
}

// Take returns a lazy generator yielding at most the first n elements.
func (g Gen[E]) Take(n int) Gen[E] {
	if n <= 0 || g.count == 0 {
		return Gen[E]{}
	}
	return Gen[E]{
		fn:    g.fn,
		count: min(n, g.count),
	}
}

// Skip returns a lazy generator skipping the first n elements.
func (g Gen[E]) Skip(n int) Gen[E] {
	if n <= 0 {
		return g
	}
	if n >= g.count {
		return Gen[E]{}
	}
	fn := g.fn
	return Gen[E]{
		fn: func(index int) E {
			return fn(index + n)
		},
		count: g.count - n,
	}
}

// ToVec evaluates the generator into a new vector.
func (g Gen[E]) ToVec() Vec[E] {
	if g.count == 0 {
		return Vec[E]{}
	}
	rs := make(Vec[E], g.count)
	for i := range g.count {
		rs[i] = g.fn(i)
	}
	return rs
}
