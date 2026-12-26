package folderhost

import (
	"context"

	witfolders "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/folders"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type folders struct {
	owner extension.ID
	ports folderport.FoldersPorts
}

func New(
	owner extension.ID,
	ports folderport.FoldersPorts,
) witfolders.Host {
	return &folders{owner: owner, ports: ports}
}

func (f *folders) call(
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
