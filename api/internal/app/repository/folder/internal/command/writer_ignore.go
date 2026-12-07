package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func (w *Writer) SetIgnorePatterns(
	ctx context.Context,
	cmd IgnoreSet,
) (
	folder.Tree,
	error,
) {
	return w.tree(ctx, cmd)
}
