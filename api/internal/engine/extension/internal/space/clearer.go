package space

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

const clearIgnoreFailure = "extension: clear ignore patterns of %s: %w"

type Clearer struct {
	Spaces portspace.Reader
	Lister portfolder.Lister
	Ignore portfolder.IgnoreSetter
}

func (c Clearer) Clear(
	ctx context.Context,
	owner domain.ExtensionID,
) error {
	spaces, err := c.Spaces.List(ctx)
	if err != nil {
		return fmt.Errorf(clearIgnoreFailure, owner, err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, c.clearSpace(ctx, owner, held.ID))
	}
	return errors.Join(failures...)
}

func (c Clearer) clearSpace(
	ctx context.Context,
	owner domain.ExtensionID,
	spaceID string,
) error {
	folders, err := c.Lister.List(ctx, owner, spaceID)
	if err != nil {
		return fmt.Errorf(clearIgnoreFailure, owner, err)
	}
	var failures []error
	for _, owned := range folders {
		key := model.FolderKey(owned.OwnerKey)
		failures = append(failures, c.Ignore.SetIgnorePatterns(ctx, owner, spaceID, key, nil))
	}
	return errors.Join(failures...)
}
