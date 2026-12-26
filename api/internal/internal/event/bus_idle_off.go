//go:build !testhooks

package event

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindBusIdle(
	_ func(
		idle option.BusIdle,
		rest option.BusIdle,
	),
	_ *bus.Bus,
) {
}
