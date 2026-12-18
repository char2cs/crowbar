package main

import (
	"time"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type hookClock interface {
	internal.Clock
	runtime.Clock
	Advance(
		by time.Duration,
	)
}
