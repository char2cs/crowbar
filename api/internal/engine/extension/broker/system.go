package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

func SystemBackend() (backend secret.Backend) {
	return secret.System()
}

func SystemClock() (system clock.Clock) {
	return clock.System()
}

func DefaultLimits() (limits launch.Limits) {
	return process.DefaultLimits()
}
