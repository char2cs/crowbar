package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const noCallContext = "the call has no context"

type Folders struct {
	owner domain.ExtensionID
	ports FoldersPorts
}

func NewFolders(
	owner domain.ExtensionID,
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
		return model.Context{}, model.Failed{Reason: noCallContext}
	}
	return built, nil
}
