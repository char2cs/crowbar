package terminal

import "time"

type Options struct {
	Sessions SessionStore
	Home     string
	Clock    func() time.Time
	Ticks    <-chan time.Time
	Limits   Limits
}
