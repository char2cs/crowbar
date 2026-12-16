package newthread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Roster struct {
	folders    RosterFolders
	extensions RosterExtensions
}

func NewRoster(
	folders RosterFolders,
	extensions RosterExtensions,
) *Roster {
	return &Roster{folders: folders, extensions: extensions}
}

func (r *Roster) Of(
	ctx context.Context,
	space string,
	folder string,
) (
	contributors Contributors,
	err error,
) {
	contributors.Owner, contributors.OwnerKey, err = r.owner(ctx, space, folder)
	if err != nil {
		return Contributors{}, fmt.Errorf("newthread: roster of %s: owner: %w", folder, err)
	}
	contributors.Declared, err = r.extensions.Footers(ctx)
	if err != nil {
		return Contributors{}, fmt.Errorf("newthread: roster of %s: footers: %w", folder, err)
	}
	return contributors, nil
}

func (r *Roster) owner(
	ctx context.Context,
	space string,
	folder string,
) (
	owner domain.ExtensionID,
	key string,
	err error,
) {
	if folder == "" {
		return "", "", nil
	}
	snapshot, err := r.folders.Tree(ctx, space)
	if err != nil {
		return "", "", err
	}
	held, found := snapshot.Tree.Folder(folder)
	if !found || held.Owner().IsUser() {
		return "", "", nil
	}
	candidate := domain.ExtensionID(held.Owner().String())
	declares, err := r.extensions.DeclaresFooter(ctx, candidate)
	if err != nil || !declares {
		return "", "", err
	}
	return candidate, held.OwnerKey, nil
}
