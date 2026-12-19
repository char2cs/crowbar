//go:build !testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
)

func bindBusIdle(
	_ func(idle BusIdle),
	_ *bus.Bus,
) {
}
