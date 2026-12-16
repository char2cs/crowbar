package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const ownedFolderFailure = "extension: folders of %s in space %s: %w"

func (e *Extension) keyed(
	ctx context.Context,
	id domain.ExtensionID,
	call CallContext,
) (
	keyed CallContext,
	err error,
) {
	named := call.FolderID != "" && call.FolderKey == ""
	if !named || call.SpaceID == "" {
		return call, nil
	}
	owned, err := e.folders.List(ctx, id, call.SpaceID)
	if err != nil {
		return call, fmt.Errorf(ownedFolderFailure, id, call.SpaceID, err)
	}
	for _, held := range owned {
		if held.ID == call.FolderID {
			call.FolderKey = model.FolderKey(held.OwnerKey)
		}
	}
	return call, nil
}
