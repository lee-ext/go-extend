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
		fmt.Printf("Error: %v\n", e.Error())
	default:
		fmt.Printf("Unknown error: %#v\n", e)
	}
}

// Launch runs fn in a goroutine and calls deferFn with the recovered panic or nil.
func Launch(fn func(), deferFn func(any)) {
	go func() {
		defer func() {
			deferFn(recover())
		}()
		fn()
	}()
}

// LaunchSturdy runs fn in a goroutine and restarts after each return or panic, using a
// one-second default delay.
func LaunchSturdy(fn func(), deferFn func(any), delay ...time.Duration) {
	go func() {
		defer func() {
			deferFn(recover())
			restartDelay := time.Second
			if len(delay) > 0 {
				restartDelay = delay[0]
			}
			time.Sleep(restartDelay)
			LaunchSturdy(fn, deferFn, restartDelay)
		}()
		fn()
	}()
}
