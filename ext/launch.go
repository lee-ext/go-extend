package ext

import (
	"fmt"
	"time"
)

// DeferFn_ prints non-nil panic values.
func DeferFn_(r any) {
	switch e := r.(type) {
	case nil:
		break
	case error:
		fmt.Printf("Error: %v\n", e)
	default:
		fmt.Printf("Unknown error: %#v\n", e)
	}
}

// Launch runs fn in a goroutine and calls deferFn with the recovered panic or nil.
func Launch(fn func(), deferFn func(any)) {
	go func() {
		defer func() {
			r := recover()
			if deferFn != nil {
				deferFn(r)
			}
		}()
		fn()
	}()
}

const _LaunchSturdyMinDelay = 100 * time.Millisecond

// LaunchSturdy runs fn in a goroutine and restarts after each return or panic.
// It uses a one-second default delay and enforces a 100ms minimum delay.
// Callers coordinate any cancellation inside fn.
func LaunchSturdy(fn func(), deferFn func(any), delay ...time.Duration) {
	restartDelay := time.Second
	if len(delay) > 0 {
		restartDelay = max(delay[0], _LaunchSturdyMinDelay)
	}
	go func() {
		run := func() {
			defer func() {
				r := recover()
				if deferFn != nil {
					deferFn(r)
				}
			}()
			fn()
		}
		for {
			run()
			time.Sleep(restartDelay)
		}
	}()
}
