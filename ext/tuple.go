package ext

import "fmt"

type T2[E0, E1 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
}

type T3[E0, E1, E2 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
}

type T4[E0, E1, E2, E3 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
}

type T5[E0, E1, E2, E3, E4 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
}

type T6[E0, E1, E2, E3, E4, E5 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
}

type T7[E0, E1, E2, E3, E4, E5, E6 any] struct {
	V0 E0 `json:"v0"`
	V1 E1 `json:"v1"`
	V2 E2 `json:"v2"`
	V3 E3 `json:"v3"`
	V4 E4 `json:"v4"`
	V5 E5 `json:"v5"`
	V6 E6 `json:"v6"`
}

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

func (t T2[E0, E1]) D() (E0, E1) {
	return t.V0, t.V1
}

func (t T3[E0, E1, E2]) D() (E0, E1, E2) {
	return t.V0, t.V1, t.V2
}

func (t T4[E0, E1, E2, E3]) D() (E0, E1, E2, E3) {
	return t.V0, t.V1, t.V2, t.V3
}

func (t T5[E0, E1, E2, E3, E4]) D() (E0, E1, E2, E3, E4) {
	return t.V0, t.V1, t.V2, t.V3, t.V4
}

func (t T6[E0, E1, E2, E3, E4, E5]) D() (E0, E1, E2, E3, E4, E5) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5
}

func (t T7[E0, E1, E2, E3, E4, E5, E6]) D() (E0, E1, E2, E3, E4, E5, E6) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6
}

func (t T8[E0, E1, E2, E3, E4, E5, E6, E7]) D() (E0, E1, E2, E3, E4, E5, E6, E7) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7
}

func (t T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]) D() (E0, E1, E2, E3, E4, E5, E6, E7, E8) {
	return t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7, t.V8
}

func (t T2[E0, E1]) String() string {
	return fmt.Sprintf("(%v,%v)", t.V0, t.V1)
}

func (t T3[E0, E1, E2]) String() string {
	return fmt.Sprintf("(%v,%v,%v)", t.V0, t.V1, t.V2)
}

func (t T4[E0, E1, E2, E3]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3)
}

func (t T5[E0, E1, E2, E3, E4]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4)
}

func (t T6[E0, E1, E2, E3, E4, E5]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5)
}

func (t T7[E0, E1, E2, E3, E4, E5, E6]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6)
}

func (t T8[E0, E1, E2, E3, E4, E5, E6, E7]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7)
}

func (t T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]) String() string {
	return fmt.Sprintf("(%v,%v,%v,%v,%v,%v,%v,%v,%v)", t.V0, t.V1, t.V2, t.V3, t.V4, t.V5, t.V6, t.V7, t.V8)
}

func T2_[E0, E1 any](v0 E0, v1 E1) T2[E0, E1] {
	return T2[E0, E1]{v0, v1}
}

func T3_[E0, E1, E2 any](v0 E0, v1 E1, v2 E2) T3[E0, E1, E2] {
	return T3[E0, E1, E2]{v0, v1, v2}
}

func T4_[E0, E1, E2, E3 any](v0 E0, v1 E1, v2 E2, v3 E3) T4[E0, E1, E2, E3] {
	return T4[E0, E1, E2, E3]{v0, v1, v2, v3}
}

func T5_[E0, E1, E2, E3, E4 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4) T5[E0, E1, E2, E3, E4] {
	return T5[E0, E1, E2, E3, E4]{v0, v1, v2, v3, v4}
}

func T6_[E0, E1, E2, E3, E4, E5 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5) T6[E0, E1, E2, E3, E4, E5] {
	return T6[E0, E1, E2, E3, E4, E5]{v0, v1, v2, v3, v4, v5}
}

func T7_[E0, E1, E2, E3, E4, E5, E6 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6) T7[E0, E1, E2, E3, E4, E5, E6] {
	return T7[E0, E1, E2, E3, E4, E5, E6]{v0, v1, v2, v3, v4, v5, v6}
}

func T8_[E0, E1, E2, E3, E4, E5, E6, E7 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6, v7 E7) T8[E0, E1, E2, E3, E4, E5, E6, E7] {
	return T8[E0, E1, E2, E3, E4, E5, E6, E7]{v0, v1, v2, v3, v4, v5, v6, v7}
}

func T9_[E0, E1, E2, E3, E4, E5, E6, E7, E8 any](v0 E0, v1 E1, v2 E2, v3 E3, v4 E4, v5 E5, v6 E6, v7 E7, v8 E8) T9[E0, E1, E2, E3, E4, E5, E6, E7, E8] {
	return T9[E0, E1, E2, E3, E4, E5, E6, E7, E8]{v0, v1, v2, v3, v4, v5, v6, v7, v8}
}
