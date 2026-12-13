package main

import (
	"time"

	"github.com/char2cs/crowbar/api/internal"
)

type hookClock interface {
	internal.Clock
	Advance(
		by time.Duration,
	)
}
