package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func NewGate(deps keeper.Deps) check.Gate {
	return check.New(record.New(deps.Store))
}

type Service interface {
	keeper.Keeper
	check.Gate
	Actions
}

func New(
	deps keeper.Deps,
	folders store.Listing,
	rows toggle.Rows,
) Service {
	keep := keeper.New(deps)
	return lockService{
		Keeper: keep,
		Gate:   check.New(record.New(deps.Store)),
		Locker: toggle.New(keep, folders, rows),
	}
}
