package shell

import "time"

type patience struct {
	poll time.Duration
	wait time.Duration
}
