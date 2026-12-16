package test

// panics reports whether fn panics.
func panics(fn func()) (p bool) {
	defer func() {
		if r := recover(); r != nil {
			p = true
		}
	}()
	fn()
	return
}

// panicValue returns the value recovered from fn, or nil if fn does not panic.
func panicValue(fn func()) (r any) {
	defer func() {
		r = recover()
	}()
	fn()
	return
}
