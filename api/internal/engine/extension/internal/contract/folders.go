package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const noCallContext = "the call has no context"

type Folders struct {
	owner extension.ID
	ports FoldersPorts
}

func NewFolders(
	owner extension.ID,
	ports FoldersPorts,
) *Folders {
	return &Folders{owner: owner, ports: ports}
}

func (f *Folders) call(
	ctx context.Context,
) (
	built model.Context,
	err error,
) {
	built, found := Bound(ctx)
	if !found {
		return model.Context{}, fault.Failed{Reason: noCallContext}
	}
	return built, nil
}
