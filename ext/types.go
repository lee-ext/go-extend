package ext

// Unit represents a value with no payload.
type Unit struct{}

// String returns a textual representation.
func (Unit) String() string {
	return "unit"
}

// Signed accepts signed integer types and their defined types.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Unsigned accepts unsigned integer types and their defined types.
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Integer accepts signed and unsigned integer types.
type Integer interface {
	Signed | Unsigned
}

// Float accepts floating-point types and their defined types.
type Float interface {
	~float32 | ~float64
}

// Number accepts integer and floating-point types.
type Number interface {
	Integer | Float
}

// Iterator supports callback traversal with a length hint.
type Iterator[T any] interface {
	ForEach(func(T))
	ForEachWhile(func(T) bool) bool
	Len() int
	Empty() bool
}

// FromIterator accepts elements while returning the updated container.
type FromIterator[T, TS any] interface {
	AppendSelf(T) TS
}
