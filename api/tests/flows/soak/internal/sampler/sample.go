package sampler

import "time"

type Sample struct {
	At            time.Duration
	PID           int
	RSSKiB        int64
	Goroutines    int
	ExpiredLeases int
	DeadLetters   int
}
