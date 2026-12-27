package gitspace

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type Locks struct {
	Refused map[string]bool
	Failure error
	Synced  []site.Folder
	SyncErr error
}

func (l *Locks) Check(
	key string,
	operation scope.Operation,
) error {
	if l.Failure != nil {
		return l.Failure
	}
	if l.Refused[key] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

func (l *Locks) SyncProtected(folder site.Folder) error {
	l.Synced = append(l.Synced, folder)
	return l.SyncErr
}
