//go:build testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
)

func WithBusIdle(
	bind func(idle BusIdle),
) Option {
	return func(o *rootOpts) {
		o.bindIdle = bind
	}
}

func bindBusIdle(
	bind func(idle BusIdle),
	events *bus.Bus,
) {
	if bind == nil {
		return
	}
	bind(events.Idle)
}
