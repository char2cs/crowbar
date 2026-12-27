package schedule

import (
	"errors"
	"fmt"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	schedulerow "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

type protector struct {
	locks Locks
}

func (p protector) Protect(
	_ string,
	folder schedulerow.Folder,
) (
	locked bool,
	err error,
) {
	target := site.Folder{ID: folder.ID, Owner: folder.Key, Kind: scope.Kind(folder.Kind)}
	var protectErr error
	if err = p.locks.SyncProtected(target); err != nil {
		protectErr = fmt.Errorf("schedule: protect %s: %w", folder.Key, err)
	}
	locked, err = row.Locked(p.locks, folder.Key)
	return locked, errors.Join(protectErr, err)
}
