package extension

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	removeValues        = "{}"
	removeFolderFailure = "extension: remove folder %s of %s: %w"
)

type SpaceOwners struct {
	extension *Extension
}

func NewSpaceOwners(
	extension *Extension,
) *SpaceOwners {
	return &SpaceOwners{extension: extension}
}

func (o *SpaceOwners) Owners() (
	owners []folder.SpaceOwner,
) {
	for _, held := range o.extension.registry.FolderOwners() {
		owners = append(owners, folder.SpaceOwner{
			ID:      held.ID,
			Name:    held.Name,
			Enabled: held.Enabled,
			Removes: held.Remove != "",
		})
	}
	return owners
}

func (o *SpaceOwners) Remove(
	ctx context.Context,
	removal folder.SpaceRemoval,
) error {
	owners := o.extension.registry.FolderOwners()
	index := slices.IndexFunc(owners, func(held registry.FolderOwner) bool { return held.ID == removal.Owner })
	if index < 0 || owners[index].Remove == "" {
		return model.NotFound{What: "remove action of " + removal.Owner.String()}
	}
	call, err := o.extension.callIn(ctx, removal.Folder.Space)
	if err != nil {
		return err
	}
	call.FolderID = removal.Folder.ID
	call.FolderKey = model.FolderKey(removal.Folder.OwnerKey)
	call.IdempotencyKey = removal.Key
	call.Consent = &removal.Consent
	if _, err = o.extension.Action(ctx, removal.Owner, owners[index].Remove, removal.Origin, call, removeValues); err != nil {
		return fmt.Errorf(removeFolderFailure, removal.Folder.ID, removal.Owner, err)
	}
	return nil
}
