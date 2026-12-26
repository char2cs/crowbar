package installation

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (l *install) detachFolders(
	ctx context.Context,
	id extension.ID,
) error {
	spaces, err := l.spaces.List(ctx)
	if err != nil {
		return err
	}
	owner := domainfolder.ExtensionOwner(id)
	var failures []error
	for _, held := range spaces {
		failures = append(failures, l.detachSpace(ctx, held.ID, owner))
	}
	return errors.Join(failures...)
}

func (l *install) detachSpace(
	ctx context.Context,
	space string,
	owner domainfolder.Owner,
) error {
	if _, err := l.folders.DetachAllOf(ctx, space, owner); err != nil {
		return err
	}
	_, err := l.folders.DeleteEmptyOf(ctx, space, owner, apply.CommandWorking(apply.Never))
	return err
}
