//go:build !testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/option"
)

func bindBusIdle(
	_ func(idle option.BusIdle),
	_ *bus.Bus,
) {
}
