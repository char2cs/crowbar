package keeper

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper/port"
)

type Keeper interface {
	port.Sync
	port.Latch
	port.Strategies
}
