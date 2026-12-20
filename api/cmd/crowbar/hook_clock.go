package main

import (
	"time"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type hookClock interface {
	internal.Clock
	budget.Clock
	Advance(
		by time.Duration,
	)
}
