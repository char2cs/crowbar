package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/check"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/toggle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

type Service interface {
	SyncProtected(folder site.Folder) error
	SyncUnprotected(folder site.Folder) error
	Lock(folder site.Folder) error
	Unlock(folder site.Folder) error
	Strategy(owner string) (
		strategy scope.Strategy,
		err error,
	)
	SetStrategy(
		owner string,
		strategy scope.Strategy,
	) error
	Check(
		owner string,
		operation scope.Operation,
	) error
	Actions() map[string]route.ActionFunc
}

func New(deps keeper.Deps) Service {
	keep := keeper.New(deps)
	return lockService{
		Keeper:  keep,
		Checker: check.New(record.New(deps.Store)),
		Locker:  toggle.New(keep),
	}
}
