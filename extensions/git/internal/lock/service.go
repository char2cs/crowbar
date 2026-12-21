package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

type Service interface {
	keeper.Keeper
	check.Gate
	Actions
}

func New(deps keeper.Deps) Service {
	keep := keeper.New(deps)
	return lockService{
		Keeper: keep,
		Gate:   check.New(record.New(deps.Store)),
		Locker: toggle.New(keep),
	}
}
