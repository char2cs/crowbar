//go:build testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindBusIdle(
	bind func(idle option.BusIdle),
	events *bus.Bus,
) {
	if bind == nil {
		return
	}
	bind(events.Idle)
}
