package importworld

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

func (w *World) PutIcon(image []byte) (
	reference string,
	err error,
) {
	if w.PutErr != nil {
		return "", w.PutErr
	}
	w.Stored = append(w.Stored, image)
	return fmt.Sprintf("image:%d", len(w.Stored)), nil
}

func (w *World) OwnerImage(_ string) (
	image []byte,
	err error,
) {
	return w.Owner, w.OwnerErr
}

func (w *World) Stat(path string) (
	found bool,
	err error,
) {
	_, found = w.Files[path]
	return found, w.StatErr
}

func (w *World) Read(path string) (
	content []byte,
	err error,
) {
	return w.Files[path], nil
}

func (w *World) SyncProtected(locked site.Folder) error {
	w.Locks = append(w.Locks, locked)
	return nil
}

func (w *World) ReconcileRepo(
	spaceID string,
	key string,
) error {
	w.Reconciled = append(w.Reconciled, spaceID)
	w.ReconciledKeys = append(w.ReconciledKeys, key)
	return nil
}

func (w *World) Refresh(
	_ string,
	key string,
) error {
	w.RefreshedKeys = append(w.RefreshedKeys, key)
	return nil
}

func (w *World) Warn(message string) {
	w.Warnings = append(w.Warnings, message)
}

func (w *World) Offer(
	space string,
	stored store.Entry,
) {
	w.Offered = append(w.Offered, fmt.Sprintf("%s %s after %d lock", space, stored.Spec.Key, len(w.Locks)))
}
