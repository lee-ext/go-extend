package ext

import "fmt"

// T2 holds 2 independently typed elements.
type T2[E0, E1 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
}

// T3 holds 3 independently typed elements.
type T3[E0, E1, E2 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
}

// T4 holds 4 independently typed elements.
type T4[E0, E1, E2, E3 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
}

// T5 holds 5 independently typed elements.
type T5[E0, E1, E2, E3, E4 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
}

// T6 holds 6 independently typed elements.
type T6[E0, E1, E2, E3, E4, E5 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
}

// T7 holds 7 independently typed elements.
type T7[E0, E1, E2, E3, E4, E5, E6 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
	V6 E6 `json:"v6"`
}

// T8 holds 8 independently typed elements.
type T8[E0, E1, E2, E3, E4, E5, E6, E7 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
	V6 E6 `json:"v6"`
	V7 E7 `json:"v7"`
}

// T9 holds 9 independently typed elements.
type T9[E0, E1, E2, E3, E4, E5, E6, E7, E8 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
	V6 E6 `json:"v6"`
	V7 E7 `json:"v7"`
	V8 E8 `json:"v8"`
}

// D returns the elements in field order.
func (t T2[E0, E1]) D() (E0, E1) {
	return t.V0, t.V1
}

// D returns the elements in field order.
func (t T3[E0, E1, E2]) D() (E0, E1, E2) {
	return t.V0, t.V1, t.V2
}

// D returns the elements in field order.
func (t T4[E0, E1, E2, E3]) D() (E0, E1, E2, E3) {
	return t.V0, t.V1, t.V2, t.V3
}

// D returns the elements in field order.
func (t T5[E0, E1, E2, E3, E4]) D() (E0, E1, E2, E3, E4) {
	return t.V0, t.V1, t.V2, t.V3, t.V4
}

// D returns the elements in field order.
func (t T6[E0, E1, E2, E3, E4, E5]) D() (E0, E1, E2, E3, E4, E5) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5
}

// D returns the elements in field order.
func (t T7[E0, E1, E2, E3, E4, E5, E6]) D() (E0, E1, E2, E3, E4, E5, E6) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6
}

// D returns the elements in field order.
func (t T8[E0, E1, E2, E3, E4, E5, E6, E7]) D() (E0, E1, E2, E3, E4, E5, E6, E7) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7
}

// D returns the elements in field order.
func (t T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]) D() (E0, E1, E2, E3, E4, E5, E6, E7, E8) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7, t.V8
}

// String returns a textual representation.
func (t T2[E0, E1]) String() string {
	return fmt.Sprintf("(%v,%v)", t.V0, t.V1)
}

// String returns a textual representation.
func (t T3[E0, E1, E2]) String() string {
	return fmt.Sprintf("(%v,%v,%v)", t.V0, t.V1, t.V2)
}

// String returns a textual representation.
func (t T4[E0, E1, E2, E3]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3)
}

// String returns a textual representation.
func (t T5[E0, E1, E2, E3, E4]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4)
}

// String returns a textual representation.
func (t T6[E0, E1, E2, E3, E4, E5]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5)
}

// String returns a textual representation.
func (t T7[E0, E1, E2, E3, E4, E5, E6]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6)
}

// String returns a textual representation.
func (t T8[E0, E1, E2, E3, E4, E5, E6, E7]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7)
}

// String returns a textual representation.
func (t T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7, t.V8)
}

// T2_ constructs a tuple from its elements.
func T2_[E0, E1 any](v0 E0, v1 E1) T2[E0, E1] {
	return T2[E0, E1]{v0, v1}
}

// T3_ constructs a tuple from its elements.
func T3_[E0, E1, E2 any](v0 E0, v1 E1, v2 E2) T3[E0, E1, E2] {
	return T3[E0, E1, E2]{v0, v1, v2}
}

// T4_ constructs a tuple from its elements.
func T4_[E0, E1, E2, E3 any](v0 E0, v1 E1, v2 E2, v3 E3) T4[E0, E1, E2, E3] {
	return T4[E0, E1, E2, E3]{v0, v1, v2, v3}
}

// T5_ constructs a tuple from its elements.
func T5_[E0, E1, E2, E3, E4 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4) T5[E0, E1, E2, E3, E4] {
	return T5[E0, E1, E2, E3, E4]{v0, v1, v2, v3, v4}
}

// T6_ constructs a tuple from its elements.
func T6_[E0, E1, E2, E3, E4, E5 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5) T6[E0, E1, E2, E3, E4, E5] {
	return T6[E0, E1, E2, E3, E4, E5]{v0, v1, v2, v3, v4, v5}
}

// T7_ constructs a tuple from its elements.
func T7_[E0, E1, E2, E3, E4, E5, E6 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6) T7[E0, E1, E2, E3, E4, E5, E6] {
	return T7[E0, E1, E2, E3, E4, E5, E6]{v0, v1, v2, v3, v4, v5, v6}
}

// T8_ constructs a tuple from its elements.
func T8_[E0, E1, E2, E3, E4, E5, E6, E7 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6, v7 E7) T8[E0, E1, E2, E3, E4, E5, E6, E7] {
	return T8[E0, E1, E2, E3, E4, E5, E6, E7]{v0, v1, v2, v3, v4, v5, v6, v7}
}

// T9_ constructs a tuple from its elements.
func T9_[E0, E1, E2, E3, E4, E5, E6, E7, E8 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6, v7 E7, v8 E8) T9[E0, E1, E2, E3, E4, E5, E6, E7, E8] {
	return T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]{v0, v1, v2, v3, v4, v5, v6, v7, v8}
}
