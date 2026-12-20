package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	keeper "github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

type Ports struct {
	Store       storage.LockStore
	Badges      decoration.Badges
	Actions     decoration.Actions
	Constraints constraint.Rules
}

func NewDeps(ports Ports) keeper.Deps {
	return keeper.Deps{
		Store:       ports.Store,
		Badges:      ports.Badges,
		Actions:     ports.Actions,
		Constraints: ports.Constraints,
	}
}
