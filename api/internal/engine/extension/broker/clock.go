package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
)

type Clock = process.Clock

func SystemClock() (clock Clock) {
	return process.SystemClock()
}
