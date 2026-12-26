package clock

import (
	"time"
)

type Sleeper interface {
	After(d time.Duration) <-chan time.Time
}
