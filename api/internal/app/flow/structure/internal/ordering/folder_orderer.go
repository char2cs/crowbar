package ordering

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type folderOrderer struct {
	folders Folders
	working threadview.Working
}

func New(
	folders Folders,
	working threadview.Working,
) Orderer {
	return &folderOrderer{folders: folders, working: working}
}

func (o *folderOrderer) ReorderFolder(
	ctx context.Context,
	req request.ReorderFolder,
) (
	layout tree.Tree,
	err error,
) {
	layout, err = o.folders.Reorder(ctx, req.Space, req.ID, req.Index, o.working)
	if err != nil {
		return tree.Tree{}, fmt.Errorf("structure: reorder folder %s: %w", req.ID, err)
	}
	return layout, nil
}
