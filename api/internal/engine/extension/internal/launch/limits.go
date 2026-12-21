package launch

import "time"

type Limits struct {
	PerOwner       int
	Total          int
	ChildBuffer    int
	CallOutput     int
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration
	Grace          time.Duration
	DrainWait      time.Duration
}
