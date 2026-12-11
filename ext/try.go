package ext

// Try panics if err is non-nil.
func Try(err error) {
	if err != nil {
		panic(err)
	}
}

// Try1 returns the values or panics if e is non-nil.
func Try1[E0 any](t0 E0, e error) E0 {
	Try(e)
	return t0
}

// Try2 returns the values or panics if e is non-nil.
func Try2[E0, E1 any](t0 E0, t1 E1, e error) (E0, E1) {
	Try(e)
	return t0, t1
}

// Try3 returns the values or panics if e is non-nil.
func Try3[E0, E1, E2 any](t0 E0, t1 E1, t2 E2, e error) (E0, E1, E2) {
	Try(e)
	return t0, t1, t2
}

// Try4 returns the values or panics if e is non-nil.
func Try4[E0, E1, E2, E3 any](t0 E0, t1 E1, t2 E2, t3 E3, e error) (E0, E1, E2, E3) {
	Try(e)
	return t0, t1, t2, t3
}

// Try5 returns the values or panics if e is non-nil.
func Try5[E0, E1, E2, E3, E4 any](t0 E0, t1 E1, t2 E2, t3 E3, t4 E4, e error) (E0, E1, E2, E3, E4) {
	Try(e)
	return t0, t1, t2, t3, t4
}

// Try6 returns the values or panics if e is non-nil.
func Try6[E0, E1, E2, E3, E4, E5 any](
	t0 E0, t1 E1, t2 E2, t3 E3, t4 E4, t5 E5, e error,
) (E0, E1, E2, E3, E4, E5) {
	Try(e)
	return t0, t1, t2, t3, t4, t5
}

// Try7 returns the values or panics if e is non-nil.
func Try7[E0, E1, E2, E3, E4, E5, E6 any](
	t0 E0, t1 E1, t2 E2, t3 E3, t4 E4, t5 E5, t6 E6, e error,
) (E0, E1, E2, E3, E4, E5, E6) {
	Try(e)
	return t0, t1, t2, t3, t4, t5, t6
}

// Try8 returns the values or panics if e is non-nil.
func Try8[E0, E1, E2, E3, E4, E5, E6, E7 any](
	t0 E0, t1 E1, t2 E2, t3 E3, t4 E4, t5 E5, t6 E6, t7 E7, e error,
) (E0, E1, E2, E3, E4, E5, E6, E7) {
	Try(e)
	return t0, t1, t2, t3, t4, t5, t6, t7
}

// Try9 returns the values or panics if e is non-nil.
func Try9[E0, E1, E2, E3, E4, E5, E6, E7, E8 any](
	t0 E0, t1 E1, t2 E2, t3 E3, t4 E4, t5 E5, t6 E6, t7 E7, t8 E8, e error,
) (E0, E1, E2, E3, E4, E5, E6, E7, E8) {
	Try(e)
	return t0, t1, t2, t3, t4, t5, t6, t7, t8
}
