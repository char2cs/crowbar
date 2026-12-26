//go:build testhooks

package event

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindBusIdle(
	bind func(
		idle option.BusIdle,
		rest option.BusIdle,
	),
	events *bus.Bus,
) {
	if bind == nil {
		return
	}
	bind(events.Idle, events.Rest)
}
