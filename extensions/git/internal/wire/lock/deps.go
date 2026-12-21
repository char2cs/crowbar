package lock

import (
	keeper "github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func NewDeps(ports Ports) keeper.Deps {
	return keeper.Deps{
		Store:       ports.Store,
		Badges:      ports.Badges,
		Actions:     ports.Actions,
		Constraints: ports.Constraints,
	}
}
