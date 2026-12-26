package desk

import "time"

type Clock struct {
	Now   func() time.Time
	After func(time.Duration) <-chan time.Time
}
