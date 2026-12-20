package main

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/option"
)

type hookClock interface {
	option.Clock
	runtime.Clock
	Advance(
		by time.Duration,
	)
}
