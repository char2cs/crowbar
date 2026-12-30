package announce

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

const (
	listFailure = "extension: list spaces: %w"
	rowsFailure = "extension: rows of %s in space %s: %w"
)

type rows struct {
	spaces  portspace.Reader
	folders portfolder.Lister
}

func NewRows(
	spaces portspace.Reader,
	folders portfolder.Lister,
) Holder {
	return &rows{spaces: spaces, folders: folders}
}

func (r *rows) Spaces(
	ctx context.Context,
	id extension.ID,
) (
	holding []string,
	err error,
) {
	listed, err := r.spaces.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(listFailure, err)
	}
	var failures []error
	for _, held := range listed {
		folders, err := r.folders.List(ctx, id, held.ID)
		if err != nil {
			failures = append(failures, fmt.Errorf(rowsFailure, id, held.ID, err))
		}
		if len(folders) > 0 {
			holding = append(holding, held.ID)
		}
	}
	return holding, errors.Join(failures...)
}
