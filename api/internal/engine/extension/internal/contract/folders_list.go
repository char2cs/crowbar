package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const listFailure = "contract: folders list %s: %w"

func (f *Folders) List(
	ctx context.Context,
	space string,
) (
	result wit.Result[[]wit.Folder, wit.Error],
	err error,
) {
	return folderResult(f.list(ctx, space)), nil
}

func (f *Folders) list(
	ctx context.Context,
	space string,
) (
	wired []wit.Folder,
	err error,
) {
	listed, err := f.ports.Lister.List(ctx, f.owner, space)
	if err != nil {
		return nil, fmt.Errorf(listFailure, space, err)
	}
	keys := folderKeys(listed)
	wired = make([]wit.Folder, 0, len(listed))
	for _, one := range listed {
		wired = append(wired, wireFolder(one, keys))
	}
	return wired, nil
}
