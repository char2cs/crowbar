package schedule

import (
	"fmt"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	schedulerow "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

type protector struct {
	locks Locks
}

func (p protector) Protect(folder schedulerow.Folder) (
	locked bool,
	err error,
) {
	target := site.Folder{ID: folder.ID, Owner: folder.Key, Kind: scope.Kind(folder.Kind)}
	if err = p.locks.SyncProtected(target); err != nil {
		return false, fmt.Errorf("schedule: protect %s: %w", folder.Key, err)
	}
	return row.Locked(p.locks, folder.Key)
}
