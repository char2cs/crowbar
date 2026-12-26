package wire

import "time"

type Patience struct {
	Poll time.Duration
	Wait time.Duration
}
