package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
)

type Service interface {
	SyncProtected(folder Folder) error
	SyncUnprotected(folder Folder) error
	Lock(folder Folder) error
	Unlock(folder Folder) error
	Strategy(owner string) (
		strategy Strategy,
		err error,
	)
	SetStrategy(
		owner string,
		strategy Strategy,
	) error
	Check(
		owner string,
		operation Operation,
	) error
	Actions() map[string]route.ActionFunc
}

type service struct {
	keeper.Keeper
	check.Checker
	toggle.Locker
}

func New(deps Deps) Service {
	keep := keeper.New(deps)
	return service{
		Keeper:  keep,
		Checker: check.New(record.New(deps.Store)),
		Locker:  toggle.New(keep),
	}
}
