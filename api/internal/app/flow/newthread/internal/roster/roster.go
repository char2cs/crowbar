package roster

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type roster struct {
	folders    Folders
	extensions Extensions
}

func New(
	folders Folders,
	extensions Extensions,
) Lookup {
	return &roster{folders: folders, extensions: extensions}
}

func (r *roster) Of(
	ctx context.Context,
	space string,
	folder string,
) (
	contributors request.Contributors,
	err error,
) {
	contributors.Owner, contributors.OwnerKey, err = r.owner(ctx, space, folder)
	if err != nil {
		return request.Contributors{}, fmt.Errorf("newthread: roster of %s: owner: %w", folder, err)
	}
	contributors.Declared, err = r.extensions.Footers(ctx)
	if err != nil {
		return request.Contributors{}, fmt.Errorf("newthread: roster of %s: footers: %w", folder, err)
	}
	return contributors, nil
}

func (r *roster) owner(
	ctx context.Context,
	space string,
	folder string,
) (
	owner extension.ID,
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
	candidate := extension.ID(held.Owner().String())
	declares, err := r.extensions.DeclaresFooter(ctx, candidate)
	if err != nil || !declares {
		return "", "", err
	}
	return candidate, held.OwnerKey, nil
}
