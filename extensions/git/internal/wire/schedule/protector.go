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
	locks   Locks
	folders row.Folders
	rows    Rows
}

func (p protector) Protect(
	space string,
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
	if err != nil || !locked {
		return locked, errors.Join(protectErr, err)
	}
	return locked, errors.Join(protectErr, p.offer(space, folder.ID))
}

func (p protector) offer(
	space string,
	id string,
) error {
	listed, err := p.folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	for _, shown := range listed {
		if shown.ID == id {
			p.rows.Written(shown)
		}
	}
	return nil
}
