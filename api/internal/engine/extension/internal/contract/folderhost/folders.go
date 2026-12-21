package folderhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Folders struct {
	owner extension.ID
	ports folderport.FoldersPorts
}

func NewFolders(
	owner extension.ID,
	ports folderport.FoldersPorts,
) *Folders {
	return &Folders{owner: owner, ports: ports}
}

func (f *Folders) call(
	ctx context.Context,
) (
	built model.Context,
	err error,
) {
	built, found := bound.Bound(ctx)
	if !found {
		return model.Context{}, fault.Failed{Reason: bound.NoCallContext}
	}
	return built, nil
}
