package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

const clearIgnoreFailure = "extension: clear ignore patterns of %s: %w"

type ignoreClearer struct {
	spaces space.SpaceReader
	lister folder.FolderLister
	ignore folder.IgnoreSetter
}

func (c ignoreClearer) Clear(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	spaces, err := c.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf(clearIgnoreFailure, owner, err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, c.clearSpace(ctx, owner, held.ID))
	}
	return errors.Join(failures...)
}

func (c ignoreClearer) clearSpace(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
) error {
	folders, err := c.lister.List(ctx, owner, spaceID)
	if err != nil {
		return fmt.Errorf(clearIgnoreFailure, owner, err)
	}
	var failures []error
	for _, owned := range folders {
		key := model.FolderKey(owned.OwnerKey)
		failures = append(failures, c.ignore.SetIgnorePatterns(ctx, owner, spaceID, key, nil))
	}
	return errors.Join(failures...)
}
