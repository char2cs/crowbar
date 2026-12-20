package keeper

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
)

type Keeper interface {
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
}
